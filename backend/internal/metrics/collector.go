package metrics

import (
	"sync"

	"github.com/zeof/manages/internal/ssh"
)

type Collector struct {
	mu    sync.Mutex
	prev  cpuSample
	first bool
}

func NewCollector() *Collector {
	return &Collector{first: true}
}

func (c *Collector) Collect(client *ssh.Client) (*Metrics, error) {
	procStat, err := client.Run("cat /proc/stat")
	if err != nil {
		return nil, err
	}
	curr, err := ParseProcStat(procStat)
	if err != nil {
		return nil, err
	}

	c.mu.Lock()
	var cpuPct float64
	if c.first {
		cpuPct = 0
		c.first = false
	} else {
		cpuPct = CalcCPUPercent(c.prev, curr)
	}
	c.prev = curr
	c.mu.Unlock()

	freeOut, _ := client.Run("free -b")
	memUsed, memTotal, _ := ParseFreeOutput(freeOut)

	dfOut, _ := client.Run("df -kP")
	disks, _ := ParseDfOutput(dfOut)

	netOut, _ := client.Run("cat /proc/net/dev")
	net, _ := ParseNetDev(netOut)

	loadOut, _ := client.Run("cat /proc/loadavg")
	loads, _ := ParseLoadAvg(loadOut)

	uptimeOut, _ := client.Run("cat /proc/uptime")
	uptime, _ := ParseUptime(uptimeOut)

	memPct := 0.0
	if memTotal > 0 {
		memPct = float64(memUsed) / float64(memTotal) * 100
	}

	return &Metrics{
		CPUPercent:    cpuPct,
		MemoryUsed:    memUsed,
		MemoryTotal:   memTotal,
		MemoryPercent: memPct,
		Disk:          disks,
		Network:       net,
		LoadAvg:       loads,
		UptimeSeconds: uptime,
	}, nil
}

func stringsIndex(s, sub string) int {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
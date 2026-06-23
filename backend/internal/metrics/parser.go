package metrics

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

type Metrics struct {
	CPUPercent    float64            `json:"cpuPercent"`
	MemoryUsed    uint64             `json:"memoryUsed"`
	MemoryTotal   uint64             `json:"memoryTotal"`
	MemoryPercent float64            `json:"memoryPercent"`
	Disk          []DiskInfo         `json:"disk"`
	Network       map[string]NetInfo `json:"network"`
	LoadAvg       []float64          `json:"loadAvg"`
	UptimeSeconds float64            `json:"uptimeSeconds"`
}

type DiskInfo struct {
	Filesystem string  `json:"filesystem"`
	Mount      string  `json:"mount"`
	Used       uint64  `json:"used"`
	Total      uint64  `json:"total"`
	Percent    float64 `json:"percent"`
}

type NetInfo struct {
	RxBytes uint64 `json:"rxBytes"`
	TxBytes uint64 `json:"txBytes"`
}

type cpuSample struct {
	idle  uint64
	total uint64
}

func ParseProcStat(data string) (cpuSample, error) {
	scanner := bufio.NewScanner(strings.NewReader(data))
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "cpu ") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 5 {
			return cpuSample{}, fmt.Errorf("invalid cpu line")
		}
		var vals []uint64
		for _, f := range fields[1:] {
			v, err := strconv.ParseUint(f, 10, 64)
			if err != nil {
				return cpuSample{}, err
			}
			vals = append(vals, v)
		}
		var total uint64
		for _, v := range vals {
			total += v
		}
		idle := vals[3]
		if len(vals) > 4 {
			idle += vals[4]
		}
		return cpuSample{idle: idle, total: total}, nil
	}
	return cpuSample{}, fmt.Errorf("cpu line not found")
}

func CalcCPUPercent(prev, curr cpuSample) float64 {
	idleDelta := float64(curr.idle - prev.idle)
	totalDelta := float64(curr.total - prev.total)
	if totalDelta == 0 {
		return 0
	}
	return (1.0 - idleDelta/totalDelta) * 100
}

func ParseFreeOutput(data string) (used, total uint64, err error) {
	scanner := bufio.NewScanner(strings.NewReader(data))
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "Mem:") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 3 {
			return 0, 0, fmt.Errorf("invalid mem line")
		}
		total, err = strconv.ParseUint(fields[1], 10, 64)
		if err != nil {
			return
		}
		used, err = strconv.ParseUint(fields[2], 10, 64)
		return
	}
	err = fmt.Errorf("mem line not found")
	return
}

func ParseDfOutput(data string) ([]DiskInfo, error) {
	var disks []DiskInfo
	scanner := bufio.NewScanner(strings.NewReader(data))
	first := true
	for scanner.Scan() {
		if first {
			first = false
			continue
		}
		line := scanner.Text()
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 6 {
			continue
		}
		usedK, _ := strconv.ParseUint(fields[2], 10, 64)
		totalK, _ := strconv.ParseUint(fields[1], 10, 64)
		pctStr := strings.TrimSuffix(fields[4], "%")
		pct, _ := strconv.ParseFloat(pctStr, 64)
		disks = append(disks, DiskInfo{
			Filesystem: fields[0],
			Used:       usedK * 1024,
			Total:      totalK * 1024,
			Mount:      fields[5],
			Percent:    pct,
		})
	}
	return disks, scanner.Err()
}

func ParseNetDev(data string) (map[string]NetInfo, error) {
	result := make(map[string]NetInfo)
	scanner := bufio.NewScanner(strings.NewReader(data))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "Inter-") || strings.HasPrefix(line, "face") {
			continue
		}
		parts := strings.Split(line, ":")
		if len(parts) != 2 {
			continue
		}
		iface := strings.TrimSpace(parts[0])
		if iface == "lo" {
			continue
		}
		fields := strings.Fields(parts[1])
		if len(fields) < 9 {
			continue
		}
		rx, _ := strconv.ParseUint(fields[0], 10, 64)
		tx, _ := strconv.ParseUint(fields[8], 10, 64)
		result[iface] = NetInfo{RxBytes: rx, TxBytes: tx}
	}
	return result, scanner.Err()
}

func ParseLoadAvg(data string) ([]float64, error) {
	fields := strings.Fields(data)
	if len(fields) < 3 {
		return nil, fmt.Errorf("invalid loadavg")
	}
	var loads []float64
	for i := 0; i < 3; i++ {
		v, err := strconv.ParseFloat(fields[i], 64)
		if err != nil {
			return nil, err
		}
		loads = append(loads, v)
	}
	return loads, nil
}

func ParseUptime(data string) (float64, error) {
	fields := strings.Fields(data)
	if len(fields) < 1 {
		return 0, fmt.Errorf("invalid uptime")
	}
	return strconv.ParseFloat(fields[0], 64)
}
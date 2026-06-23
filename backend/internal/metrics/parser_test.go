package metrics

import "testing"

func TestParseProcStat(t *testing.T) {
	data := `cpu  3357 0 4323 1362393 0 0 0 0 0 0
cpu0 1680 0 2155 681000 0 0 0 0 0 0`
	s, err := ParseProcStat(data)
	if err != nil {
		t.Fatal(err)
	}
	if s.total == 0 {
		t.Fatal("total should be > 0")
	}
	prev := cpuSample{idle: 100, total: 200}
	curr := cpuSample{idle: 110, total: 300}
	pct := CalcCPUPercent(prev, curr)
	if pct < 0 || pct > 100 {
		t.Fatalf("cpu percent %f out of range", pct)
	}
}

func TestParseFreeOutput(t *testing.T) {
	data := `              total        used        free
Mem:       16384000000  8388608000  8000000000`
	used, total, err := ParseFreeOutput(data)
	if err != nil {
		t.Fatal(err)
	}
	if used != 8388608000 || total != 16384000000 {
		t.Fatalf("used=%d total=%d", used, total)
	}
}

func TestParseDfOutput(t *testing.T) {
	data := `Filesystem     1K-blocks    Used Available Use% Mounted on
/dev/sda1       52428800 26214400  26214400  50% /`
	disks, err := ParseDfOutput(data)
	if err != nil || len(disks) != 1 {
		t.Fatalf("err=%v len=%d", err, len(disks))
	}
	if disks[0].Mount != "/" || disks[0].Percent != 50 {
		t.Fatalf("%+v", disks[0])
	}
}

func TestParseNetDev(t *testing.T) {
	data := `Inter-|   Receive                                                |  Transmit
 face |bytes    packets errs drop fifo frame compressed multicast|bytes    packets errs drop fifo colls carrier compressed
    lo: 12345       100    0    0    0     0          0         0    12345       100    0    0    0     0       0          0
  eth0: 1000000    5000    0    0    0     0          0         0   500000    2500    0    0    0     0       0          0`
	net, err := ParseNetDev(data)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := net["eth0"]; !ok {
		t.Fatal("eth0 missing")
	}
	if net["eth0"].RxBytes != 1000000 {
		t.Fatalf("%+v", net["eth0"])
	}
}

func TestParseLoadAvg(t *testing.T) {
	loads, err := ParseLoadAvg("0.15 0.10 0.05 1/100 12345")
	if err != nil || len(loads) != 3 {
		t.Fatalf("err=%v loads=%v", err, loads)
	}
}

func TestParseUptime(t *testing.T) {
	u, err := ParseUptime("123456.78 98765.43")
	if err != nil || u != 123456.78 {
		t.Fatalf("err=%v u=%f", err, u)
	}
}
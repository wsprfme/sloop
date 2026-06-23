package process

import "testing"

func TestParsePsOutput(t *testing.T) {
	data := `USER       PID %CPU %MEM    VSZ   RSS TTY      STAT START   TIME COMMAND
root         1  0.0  0.1 169456 12345 ?        Ss   Jan01   0:01 /sbin/init
www-data   100  1.5  2.0 200000 50000 ?        S    Jan01   0:10 nginx: worker`
	procs, err := ParsePsOutput(data)
	if err != nil || len(procs) != 2 {
		t.Fatalf("err=%v len=%d", err, len(procs))
	}
	if procs[1].PID != 100 || procs[1].Command != "nginx: worker" {
		t.Fatalf("%+v", procs[1])
	}
}

func TestParseUFWStatus(t *testing.T) {
	data := `Status: active

To                         Action      From
--                         ------      ----
[ 1] 22/tcp                     ALLOW IN    Anywhere
[ 2] 80/tcp                     ALLOW IN    Anywhere`
	st, err := ParseUFWStatus(data)
	if err != nil {
		t.Fatal(err)
	}
	if !st.Enabled || len(st.Rules) != 2 {
		t.Fatalf("%+v", st)
	}
	if st.Rules[0].Number != 1 {
		t.Fatalf("%+v", st.Rules[0])
	}
}

func TestFormatUFWAddRule(t *testing.T) {
	cmd, err := FormatUFWAddRule(443, "tcp", "allow")
	if err != nil || cmd != "ufw allow 443/tcp" {
		t.Fatalf("cmd=%q err=%v", cmd, err)
	}
	_, err = FormatUFWAddRule(0, "tcp", "allow")
	if err == nil {
		t.Fatal("expected error for invalid port")
	}
}

func TestSanitizePath(t *testing.T) {
	p, err := SanitizePath("/home/user")
	if err != nil || p != "/home/user" {
		t.Fatalf("p=%q err=%v", p, err)
	}
	_, err = SanitizePath("/home/../etc")
	if err == nil {
		t.Fatal("expected traversal error")
	}
}
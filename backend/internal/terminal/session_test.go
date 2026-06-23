package terminal

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/vt"
)

func newTestSession(cols, rows int) *liveSession {
	term := vt.NewSafeEmulator(cols, rows)
	term.SetScrollbackSize(scrollbackLines)
	return &liveSession{term: term, cols: cols, rows: rows}
}

func TestSnapshotReconstructsScreen(t *testing.T) {
	s := newTestSession(80, 24)
	s.term.WriteString("\x1b[2J\x1b[H") // clear
	s.term.WriteString("hello world\r\n")
	s.term.WriteString("second line\r\n")

	snap := string(s.snapshot())

	// Plain text of the current screen should be present in the reconstruction.
	if !strings.Contains(snap, "hello world") {
		t.Fatalf("snapshot missing first line:\n%q", snap)
	}
	if !strings.Contains(snap, "second line") {
		t.Fatalf("snapshot missing second line:\n%q", snap)
	}
	// Primary buffer: should NOT switch the client into the alt screen.
	if strings.Contains(snap, "\x1b[?1049h") {
		t.Fatalf("primary-screen snapshot should not enter alt screen:\n%q", snap)
	}
	// Rows must be separated by CRLF so the cursor column resets.
	if !strings.Contains(snap, "\r\n") {
		t.Fatalf("snapshot should use CRLF between rows:\n%q", snap)
	}
}

func TestListByServerFiltersAndOrders(t *testing.T) {
	m := &SessionManager{sessions: make(map[string]*liveSession)}
	base := time.Now()
	m.sessions["a"] = &liveSession{id: "a", serverID: "srv1", label: "first", created: base}
	m.sessions["b"] = &liveSession{id: "b", serverID: "srv1", label: "second", created: base.Add(time.Second)}
	m.sessions["c"] = &liveSession{id: "c", serverID: "srv2", label: "other", created: base}
	m.sessions["d"] = &liveSession{id: "d", serverID: "srv1", label: "closed", created: base, closed: true}

	list := m.ListByServer("srv1")
	if len(list) != 2 {
		t.Fatalf("got %d sessions, want 2: %+v", len(list), list)
	}
	if list[0].ID != "a" || list[1].ID != "b" {
		t.Fatalf("wrong order/filter: %+v", list)
	}
	if list[0].Label != "first" {
		t.Fatalf("label not exposed: %+v", list[0])
	}
}

func TestSnapshotAltScreen(t *testing.T) {
	s := newTestSession(80, 24)
	// Enter the alternate screen buffer (what htop / vim / codex do).
	s.term.WriteString("\x1b[?1049h")
	s.term.WriteString("\x1b[2J\x1b[H")
	s.term.WriteString("FULLSCREEN APP")

	if !s.term.IsAltScreen() {
		t.Fatal("emulator should report alt screen active")
	}

	snap := string(s.snapshot())
	if !strings.Contains(snap, "\x1b[?1049h") {
		t.Fatalf("alt-screen snapshot must switch client to alt buffer:\n%q", snap)
	}
	if !strings.Contains(snap, "FULLSCREEN APP") {
		t.Fatalf("alt-screen snapshot missing content:\n%q", snap)
	}
}

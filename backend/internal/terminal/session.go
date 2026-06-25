package terminal

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/charmbracelet/x/vt"
	"github.com/gorilla/websocket"
	gossh "golang.org/x/crypto/ssh"
	"github.com/zeof/manages/internal/ssh"
)

const sessionTTL = 8 * time.Hour

// scrollbackLines is how much history the server-side emulator keeps and how
// much we replay on reattach. Keep it aligned with the xterm.js scrollback on
// the frontend.
const scrollbackLines = 5000

type liveSession struct {
	id         string
	serverID   string
	label      string
	client     *ssh.Client
	sess       *gossh.Session
	stdin      io.WriteCloser
	term       *vt.SafeEmulator
	cols       int
	rows       int
	created    time.Time
	lastActive time.Time
	mu         sync.Mutex
	closed     bool
	wsMu       sync.Mutex
	wsConns    map[*websocket.Conn]struct{}
}

// SessionInfo is the public, cross-device view of a live terminal session.
type SessionInfo struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

type SessionManager struct {
	mu       sync.Mutex
	sessions map[string]*liveSession

	subMu sync.Mutex
	subs  map[*subscriber]struct{}
}

// subscriber receives pushed registry snapshots for a single server.
type subscriber struct {
	serverID string
	ch       chan []SessionInfo
}

func NewSessionManager() *SessionManager {
	m := &SessionManager{
		sessions: make(map[string]*liveSession),
		subs:     make(map[*subscriber]struct{}),
	}
	go m.cleanupLoop()
	return m
}

// Subscribe registers a listener for registry changes of a server. The
// returned channel receives a fresh snapshot on every change; the cancel func
// must be called to release it.
func (m *SessionManager) Subscribe(serverID string) (<-chan []SessionInfo, func()) {
	sub := &subscriber{serverID: serverID, ch: make(chan []SessionInfo, 1)}
	m.subMu.Lock()
	m.subs[sub] = struct{}{}
	m.subMu.Unlock()
	cancel := func() {
		m.subMu.Lock()
		if _, ok := m.subs[sub]; ok {
			delete(m.subs, sub)
			close(sub.ch)
		}
		m.subMu.Unlock()
	}
	return sub.ch, cancel
}

// notify pushes the latest snapshot to every subscriber of serverID. It must be
// called without holding m.mu.
func (m *SessionManager) notify(serverID string) {
	list := m.ListByServer(serverID)
	m.subMu.Lock()
	for sub := range m.subs {
		if sub.serverID != serverID {
			continue
		}
		// Keep only the newest snapshot: drain then push, never block.
		select {
		case <-sub.ch:
		default:
		}
		select {
		case sub.ch <- list:
		default:
		}
	}
	m.subMu.Unlock()
}

// ListByServer returns the live sessions for a server, ordered by creation
// time. This is the registry that lets any device see sessions opened
// elsewhere.
func (m *SessionManager) ListByServer(serverID string) []SessionInfo {
	m.mu.Lock()
	var live []*liveSession
	for _, s := range m.sessions {
		if s.serverID == serverID && !s.closed {
			live = append(live, s)
		}
	}
	m.mu.Unlock()

	sort.Slice(live, func(i, j int) bool {
		return live[i].created.Before(live[j].created)
	})
	out := make([]SessionInfo, 0, len(live))
	for _, s := range live {
		out = append(out, SessionInfo{ID: s.id, Label: s.label})
	}
	return out
}

// Rename changes a live session's label and notifies subscribers so the new
// name shows up on every device.
func (m *SessionManager) Rename(sessionID, label string) bool {
	if label == "" {
		return false
	}
	m.mu.Lock()
	s, ok := m.sessions[sessionID]
	if ok {
		s.mu.Lock()
		s.label = label
		serverID := s.serverID
		s.mu.Unlock()
		m.mu.Unlock()
		m.notify(serverID)
		return true
	}
	m.mu.Unlock()
	return false
}

// Close terminates a session and removes it from the registry, so it
// disappears on every device.
func (m *SessionManager) Close(sessionID string) bool {
	m.mu.Lock()
	s, ok := m.sessions[sessionID]
	if ok {
		delete(m.sessions, sessionID)
	}
	m.mu.Unlock()
	if !ok {
		return false
	}
	s.close()
	m.notify(s.serverID)
	return true
}

func (m *SessionManager) GetOrCreate(
	sessionID, serverID, label string,
	factory func() (*ssh.Client, *gossh.Session, io.WriteCloser, io.Reader, io.Reader, error),
) (*liveSession, bool, error) {
	m.mu.Lock()
	if s, ok := m.sessions[sessionID]; ok && !s.closed && s.serverID == serverID {
		s.touch()
		m.mu.Unlock()
		return s, true, nil
	}
	m.mu.Unlock()

	client, sess, stdin, stdout, stderr, err := factory()
	if err != nil {
		return nil, false, err
	}

	term := vt.NewSafeEmulator(80, 24)
	term.SetScrollbackSize(scrollbackLines)

	if label == "" {
		label = "terminal"
	}
	now := time.Now()
	s := &liveSession{
		id:         sessionID,
		serverID:   serverID,
		label:      label,
		client:     client,
		sess:       sess,
		stdin:      stdin,
		term:       term,
		cols:       80,
		rows:       24,
		created:    now,
		lastActive: now,
		wsConns:    make(map[*websocket.Conn]struct{}),
	}

	m.mu.Lock()
	m.sessions[sessionID] = s
	m.mu.Unlock()

	go s.pump(stdout)
	go s.pump(stderr)
	go s.sshKeepalive()

	m.notify(serverID)

	return s, false, nil
}

func (s *liveSession) sshKeepalive() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		s.mu.Lock()
		if s.closed {
			s.mu.Unlock()
			return
		}
		s.mu.Unlock()
		_, _, _ = s.client.Raw().SendRequest("keepalive@openssh.com", true, nil)
	}
}

func (s *liveSession) pump(reader io.Reader) {
	buf := make([]byte, 4096)
	for {
		n, err := reader.Read(buf)
		if n > 0 {
			chunk := append([]byte(nil), buf[:n]...)
			// Feed the server-side terminal emulator so we can reconstruct a
			// clean screen on reattach, and broadcast the raw bytes live.
			_, _ = s.term.Write(chunk)
			s.writeAll(chunk)
		}
		if err != nil {
			return
		}
	}
}

// resize keeps the PTY and the server-side emulator in sync with the client.
func (s *liveSession) resize(cols, rows int) {
	if cols <= 0 || rows <= 0 {
		return
	}
	s.mu.Lock()
	s.cols, s.rows = cols, rows
	s.mu.Unlock()
	s.term.Resize(cols, rows)
	s.sess.WindowChange(rows, cols)
}

// snapshot reconstructs the current screen (and scrollback for the primary
// buffer) as a stream of escape sequences that, written to a fresh xterm,
// reproduces the live screen cleanly. This is what makes htop/vim/TUI apps
// reattach without garbage.
func (s *liveSession) snapshot() []byte {
	t := s.term
	var b strings.Builder

	if t.IsAltScreen() {
		// The app owns the whole screen (htop, vim, codex/grok TUI). There is
		// no scrollback in the alternate buffer; just restore the screen.
		b.WriteString("\x1b[?1049h") // switch client into the alt buffer
		b.WriteString("\x1b[2J\x1b[H")
		writeScreen(&b, t.Render())
	} else {
		b.WriteString("\x1b[?1049l")       // ensure primary buffer
		b.WriteString("\x1b[2J\x1b[3J\x1b[H") // clear screen + xterm scrollback + home
		// Replay scrollback history so the user can scroll up in a shell.
		lines := t.Scrollback().Lines()
		if len(lines) > scrollbackLines {
			lines = lines[len(lines)-scrollbackLines:]
		}
		for _, ln := range lines {
			b.WriteString(ln.Render())
			b.WriteString("\r\n")
		}
		writeScreen(&b, t.Render())
	}

	// Reset styling and restore cursor position.
	pos := t.CursorPosition()
	b.WriteString("\x1b[0m")
	fmt.Fprintf(&b, "\x1b[%d;%dH", pos.Y+1, pos.X+1)
	return []byte(b.String())
}

// writeScreen writes the emulator render (rows joined by \n) using \r\n so the
// cursor column resets between rows.
func writeScreen(b *strings.Builder, render string) {
	lines := strings.Split(render, "\n")
	for i, ln := range lines {
		b.WriteString(ln)
		if i < len(lines)-1 {
			b.WriteString("\r\n")
		}
	}
}

func (s *liveSession) writeAll(chunk []byte) {
	msg, err := json.Marshal(wsMessage{Type: "output", Data: string(chunk)})
	if err != nil {
		return
	}
	s.wsMu.Lock()
	defer s.wsMu.Unlock()
	for ws := range s.wsConns {
		ws.SetWriteDeadline(time.Now().Add(10 * time.Second))
		if err := ws.WriteMessage(websocket.TextMessage, msg); err != nil {
			delete(s.wsConns, ws)
		}
	}
}

func (s *liveSession) attach(ws *websocket.Conn) {
	s.wsMu.Lock()
	s.wsConns[ws] = struct{}{}
	s.wsMu.Unlock()
}

func (s *liveSession) detach(ws *websocket.Conn) {
	s.wsMu.Lock()
	delete(s.wsConns, ws)
	s.wsMu.Unlock()
}

func (s *liveSession) touch() {
	s.mu.Lock()
	s.lastActive = time.Now()
	s.mu.Unlock()
}

func (s *liveSession) close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return
	}
	s.closed = true
	s.sess.Close()
	s.client.Close()
}

func (m *SessionManager) cleanupLoop() {
	ticker := time.NewTicker(5 * time.Minute)
	for range ticker.C {
		now := time.Now()
		var stale []*liveSession
		m.mu.Lock()
		for id, s := range m.sessions {
			s.mu.Lock()
			expired := now.Sub(s.lastActive) > sessionTTL
			s.mu.Unlock()
			if expired {
				delete(m.sessions, id)
				stale = append(stale, s)
			}
		}
		m.mu.Unlock()
		affected := make(map[string]struct{})
		for _, s := range stale {
			s.close()
			affected[s.serverID] = struct{}{}
		}
		for serverID := range affected {
			m.notify(serverID)
		}
	}
}

func sendOutput(ws *websocket.Conn, data []byte) error {
	msg, err := json.Marshal(wsMessage{Type: "output", Data: string(data)})
	if err != nil {
		return err
	}
	ws.SetWriteDeadline(time.Now().Add(10 * time.Second))
	return ws.WriteMessage(websocket.TextMessage, msg)
}

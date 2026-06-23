package terminal

import (
	"encoding/json"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	gossh "golang.org/x/crypto/ssh"
	"github.com/zeof/manages/internal/auth"
	"github.com/zeof/manages/internal/crypto"
	"github.com/zeof/manages/internal/ssh"
	"github.com/zeof/manages/internal/store"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type Handler struct {
	Auth      *auth.Service
	Store     *store.Store
	Encryptor *crypto.Encryptor
	Sessions  *SessionManager
}

type wsMessage struct {
	Type string `json:"type"`
	Data string `json:"data,omitempty"`
	Cols int    `json:"cols,omitempty"`
	Rows int    `json:"rows,omitempty"`
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	token := h.Auth.TokenFromRequest(r)
	if token == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if _, err := h.Auth.ValidateToken(token); err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	serverID := r.URL.Query().Get("serverId")
	sessionID := r.URL.Query().Get("sessionId")
	label := r.URL.Query().Get("label")
	if serverID == "" || sessionID == "" {
		http.Error(w, "serverId and sessionId required", http.StatusBadRequest)
		return
	}

	srv, err := h.Store.GetServer(serverID)
	if err != nil {
		http.Error(w, "server not found", http.StatusNotFound)
		return
	}

	cred, err := h.Encryptor.Decrypt(srv.EncryptedCred)
	if err != nil {
		http.Error(w, "credential error", http.StatusInternalServerError)
		return
	}

	live, reattached, err := h.Sessions.GetOrCreate(sessionID, serverID, label, func() (*ssh.Client, *gossh.Session, io.WriteCloser, io.Reader, io.Reader, error) {
		client, err := ssh.DialServer(srv, cred, func(fp string) error {
			return h.Store.UpdateHostKeyFP(serverID, fp)
		})
		if err != nil {
			return nil, nil, nil, nil, nil, err
		}

		sess, err := client.NewSession()
		if err != nil {
			client.Close()
			return nil, nil, nil, nil, nil, err
		}

		modes := gossh.TerminalModes{
			gossh.ECHO:          1,
			gossh.TTY_OP_ISPEED: 14400,
			gossh.TTY_OP_OSPEED: 14400,
		}
		if err := sess.RequestPty("xterm-256color", 24, 80, modes); err != nil {
			sess.Close()
			client.Close()
			return nil, nil, nil, nil, nil, err
		}

		stdin, err := sess.StdinPipe()
		if err != nil {
			sess.Close()
			client.Close()
			return nil, nil, nil, nil, nil, err
		}
		stdout, err := sess.StdoutPipe()
		if err != nil {
			sess.Close()
			client.Close()
			return nil, nil, nil, nil, nil, err
		}
		stderr, err := sess.StderrPipe()
		if err != nil {
			sess.Close()
			client.Close()
			return nil, nil, nil, nil, nil, err
		}
		if err := sess.Shell(); err != nil {
			sess.Close()
			client.Close()
			return nil, nil, nil, nil, nil, err
		}
		return client, sess, stdin, stdout, stderr, nil
	})
	if err != nil {
		http.Error(w, "ssh connect failed", http.StatusBadGateway)
		return
	}

	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	live.attach(ws)
	defer live.detach(ws)
	defer ws.Close()

	if reattached {
		// Reconstruct a clean screen (+ scrollback) from the server-side
		// terminal emulator instead of replaying raw bytes, so full-screen
		// apps like htop / vim / codex don't render as garbage.
		_ = sendOutput(ws, live.snapshot())
	}

	var wg sync.WaitGroup
	done := make(chan struct{})

	wg.Add(1)
	go func() {
		defer wg.Done()
		defer close(done)
		for {
			_, raw, err := ws.ReadMessage()
			if err != nil {
				return
			}
			var msg wsMessage
			if err := json.Unmarshal(raw, &msg); err != nil {
				continue
			}
			live.touch()
			switch msg.Type {
			case "input":
				live.stdin.Write([]byte(msg.Data))
			case "resize":
				if msg.Cols > 0 && msg.Rows > 0 {
					live.resize(msg.Cols, msg.Rows)
				}
			case "ping":
				pong, _ := json.Marshal(wsMessage{Type: "pong"})
				ws.WriteMessage(websocket.TextMessage, pong)
			}
		}
	}()

	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				ping, _ := json.Marshal(wsMessage{Type: "ping"})
				ws.SetWriteDeadline(time.Now().Add(10 * time.Second))
				if err := ws.WriteMessage(websocket.TextMessage, ping); err != nil {
					return
				}
			}
		}
	}()

	wg.Wait()
}
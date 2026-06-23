package terminal

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
	"github.com/zeof/manages/internal/auth"
)

// RegistryHandler is a WebSocket endpoint that pushes the live terminal session
// list for a server in real time, so tabs opened/closed on one device appear
// on others instantly.
type RegistryHandler struct {
	Auth     *auth.Service
	Sessions *SessionManager
}

type registryMessage struct {
	Type     string        `json:"type"`
	Sessions []SessionInfo `json:"sessions,omitempty"`
}

func (h *RegistryHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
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
	if serverID == "" {
		http.Error(w, "serverId required", http.StatusBadRequest)
		return
	}

	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer ws.Close()

	updates, cancel := h.Sessions.Subscribe(serverID)
	defer cancel()

	send := func(list []SessionInfo) error {
		if list == nil {
			list = []SessionInfo{}
		}
		msg, err := json.Marshal(registryMessage{Type: "sessions", Sessions: list})
		if err != nil {
			return err
		}
		ws.SetWriteDeadline(time.Now().Add(10 * time.Second))
		return ws.WriteMessage(websocket.TextMessage, msg)
	}

	// Push the current snapshot immediately on connect.
	if err := send(h.Sessions.ListByServer(serverID)); err != nil {
		return
	}

	// Detect client disconnect via a read loop.
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			if _, _, err := ws.ReadMessage(); err != nil {
				return
			}
		}
	}()

	ping := time.NewTicker(30 * time.Second)
	defer ping.Stop()

	for {
		select {
		case <-done:
			return
		case list, ok := <-updates:
			if !ok {
				return
			}
			if err := send(list); err != nil {
				return
			}
		case <-ping.C:
			ws.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := ws.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

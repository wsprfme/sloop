package api

import (
	"encoding/json"
	"net/http"

	"github.com/zeof/manages/internal/auth"
)

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid request")
		return
	}
	token, err := s.Auth.Login(req.Username, req.Password, auth.ClientIP(r))
	if err != nil {
		if err == auth.ErrTooManyAttempts {
			jsonErr(w, http.StatusTooManyRequests, "too many attempts")
			return
		}
		jsonErr(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	s.Auth.SetAuthCookie(w, token)
	s.Store.AddAuditLog("login", "user="+req.Username)
	jsonOK(w, map[string]string{"status": "ok", "username": req.Username})
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	s.Auth.ClearAuthCookie(w)
	jsonOK(w, map[string]string{"status": "ok"})
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromContext(r.Context())
	jsonOK(w, map[string]string{"username": claims.Username})
}
package api

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/zeof/manages/internal/auth"
	"github.com/zeof/manages/internal/crypto"
	"github.com/zeof/manages/internal/metrics"
	"github.com/zeof/manages/internal/process"
	sftphandler "github.com/zeof/manages/internal/sftp"
	"github.com/zeof/manages/internal/store"
	"github.com/zeof/manages/internal/terminal"
)

type Server struct {
	Auth       *auth.Service
	Store      *store.Store
	Encryptor  *crypto.Encryptor
	Metrics    *metrics.Collector
	Process    *process.Manager
	SFTP       *sftphandler.Handler
	Collectors map[string]*metrics.Collector
}

func NewRouter(s *Server, sessions *terminal.SessionManager) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
	}))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		jsonOK(w, map[string]string{"status": "ok"})
	})

	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/auth/login", s.handleLogin)
		r.Post("/auth/logout", s.handleLogout)
		r.Get("/auth/me", s.Auth.Middleware(http.HandlerFunc(s.handleMe)).ServeHTTP)

		r.Group(func(r chi.Router) {
			r.Use(s.Auth.Middleware)
			r.Get("/servers", s.handleListServers)
			r.Post("/servers", s.handleCreateServer)
			r.Get("/servers/{id}", s.handleGetServer)
			r.Put("/servers/{id}", s.handleUpdateServer)
			r.Delete("/servers/{id}", s.handleDeleteServer)
			r.Post("/servers/{id}/duplicate", s.handleDuplicateServer)
			r.Post("/servers/{id}/test", s.handleTestServer)
			r.Get("/credentials", s.handleListCredentials)
			r.Post("/credentials", s.handleCreateCredential)
			r.Delete("/credentials/{id}", s.handleDeleteCredential)
			r.Get("/servers/{id}/metrics", s.handleMetrics)
			r.Get("/servers/{id}/files", s.handleListFiles)
			r.Get("/servers/{id}/files/download", s.handleDownloadFile)
			r.Post("/servers/{id}/files/upload", s.handleUploadFile)
			r.Post("/servers/{id}/files/mkdir", s.handleMkdir)
			r.Delete("/servers/{id}/files", s.handleDeleteFile)
			r.Put("/servers/{id}/files/rename", s.handleRenameFile)
			r.Get("/servers/{id}/processes", s.handleListProcesses)
			r.Delete("/servers/{id}/processes/{pid}", s.handleKillProcess)
			r.Get("/servers/{id}/services", s.handleListServices)
			r.Post("/servers/{id}/services/{name}/{action}", s.handleServiceAction)
			r.Get("/servers/{id}/firewall", s.handleGetFirewall)
			r.Post("/servers/{id}/firewall/rules", s.handleAddFirewallRule)
			r.Delete("/servers/{id}/firewall/rules/{num}", s.handleDeleteFirewallRule)

			// Cross-device terminal session registry (in-memory).
			r.Get("/servers/{id}/terminals", func(w http.ResponseWriter, r *http.Request) {
				list := sessions.ListByServer(chi.URLParam(r, "id"))
				if list == nil {
					list = []terminal.SessionInfo{}
				}
				jsonOK(w, list)
			})
			r.Delete("/servers/{id}/terminals/{sessionId}", func(w http.ResponseWriter, r *http.Request) {
				sessions.Close(chi.URLParam(r, "sessionId"))
				jsonOK(w, map[string]string{"status": "closed"})
			})
			r.Patch("/servers/{id}/terminals/{sessionId}", func(w http.ResponseWriter, r *http.Request) {
				var body struct {
					Label string `json:"label"`
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					jsonErr(w, http.StatusBadRequest, "invalid request")
					return
				}
				sessions.Rename(chi.URLParam(r, "sessionId"), body.Label)
				jsonOK(w, map[string]string{"status": "renamed"})
			})

			r.Get("/audit", s.handleAuditLogs)
		})
	})

	termHandler := &terminal.Handler{Auth: s.Auth, Store: s.Store, Encryptor: s.Encryptor, Sessions: sessions}
	r.Handle("/ws/terminal", termHandler)

	registryHandler := &terminal.RegistryHandler{Auth: s.Auth, Sessions: sessions}
	r.Handle("/ws/terminals", registryHandler)

	return r
}

func jsonOK(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func jsonErr(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
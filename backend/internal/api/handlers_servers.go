package api

import (
	"encoding/json"
	"net/http"
	"sync"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/zeof/manages/internal/metrics"
	"github.com/zeof/manages/internal/ssh"
	"github.com/zeof/manages/internal/store"
)

type serverRequest struct {
	Label    string `json:"label"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	AuthType string `json:"authType"`
	Credential string `json:"credential"`
}

type serverResponse struct {
	store.Server
}

var collectorMu sync.Mutex

func (s *Server) handleListServers(w http.ResponseWriter, r *http.Request) {
	servers, err := s.Store.ListServers()
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "list failed")
		return
	}
	if servers == nil {
		servers = []store.Server{}
	}
	jsonOK(w, servers)
}

func (s *Server) handleGetServer(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	srv, err := s.Store.GetServer(id)
	if err != nil {
		jsonErr(w, http.StatusNotFound, "not found")
		return
	}
	srv.EncryptedCred = ""
	jsonOK(w, srv)
}

func (s *Server) handleCreateServer(w http.ResponseWriter, r *http.Request) {
	var req serverRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid request")
		return
	}
	if req.Label == "" || req.Host == "" || req.Username == "" {
		jsonErr(w, http.StatusBadRequest, "missing fields")
		return
	}
	if req.Port == 0 {
		req.Port = 22
	}
	if req.AuthType != "key" && req.AuthType != "password" {
		jsonErr(w, http.StatusBadRequest, "invalid auth type")
		return
	}
	enc, err := s.Encryptor.Encrypt(req.Credential)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "encrypt failed")
		return
	}
	srv := &store.Server{
		ID:            uuid.New().String(),
		Label:         req.Label,
		Host:          req.Host,
		Port:          req.Port,
		Username:      req.Username,
		AuthType:      req.AuthType,
		EncryptedCred: enc,
		Status:        "unknown",
	}
	if err := s.Store.CreateServer(srv); err != nil {
		jsonErr(w, http.StatusInternalServerError, "create failed")
		return
	}
	s.Store.AddAuditLog("server_create", srv.Label)
	srv.EncryptedCred = ""
	w.WriteHeader(http.StatusCreated)
	jsonOK(w, srv)
}

func (s *Server) handleUpdateServer(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	srv, err := s.Store.GetServer(id)
	if err != nil {
		jsonErr(w, http.StatusNotFound, "not found")
		return
	}
	var req serverRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid request")
		return
	}
	if req.Label != "" {
		srv.Label = req.Label
	}
	if req.Host != "" {
		srv.Host = req.Host
	}
	if req.Port > 0 {
		srv.Port = req.Port
	}
	if req.Username != "" {
		srv.Username = req.Username
	}
	if req.AuthType != "" {
		srv.AuthType = req.AuthType
	}
	if req.Credential != "" {
		enc, err := s.Encryptor.Encrypt(req.Credential)
		if err != nil {
			jsonErr(w, http.StatusInternalServerError, "encrypt failed")
			return
		}
		srv.EncryptedCred = enc
	}
	if err := s.Store.UpdateServer(srv); err != nil {
		jsonErr(w, http.StatusInternalServerError, "update failed")
		return
	}
	s.Store.AddAuditLog("server_update", srv.Label)
	srv.EncryptedCred = ""
	jsonOK(w, srv)
}

func (s *Server) handleDeleteServer(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	srv, err := s.Store.GetServer(id)
	if err != nil {
		jsonErr(w, http.StatusNotFound, "not found")
		return
	}
	if err := s.Store.DeleteServer(id); err != nil {
		jsonErr(w, http.StatusInternalServerError, "delete failed")
		return
	}
	collectorMu.Lock()
	delete(s.Collectors, id)
	collectorMu.Unlock()
	s.Store.AddAuditLog("server_delete", srv.Label)
	jsonOK(w, map[string]string{"status": "deleted"})
}

func (s *Server) connectServer(id string) (*store.Server, *ssh.Client, error) {
	srv, err := s.Store.GetServer(id)
	if err != nil {
		return nil, nil, err
	}
	cred, err := s.Encryptor.Decrypt(srv.EncryptedCred)
	if err != nil {
		return nil, nil, err
	}
	client, err := ssh.DialServer(srv, cred, func(fp string) error {
		return s.Store.UpdateHostKeyFP(id, fp)
	})
	if err != nil {
		s.Store.UpdateServerStatus(id, "offline")
		return srv, nil, err
	}
	s.Store.UpdateServerStatus(id, "online")
	return srv, client, nil
}

func (s *Server) handleTestServer(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	_, client, err := s.connectServer(id)
	if err != nil {
		jsonErr(w, http.StatusBadGateway, "connection failed: "+err.Error())
		return
	}
	defer client.Close()
	if err := client.Test(); err != nil {
		s.Store.UpdateServerStatus(id, "offline")
		jsonErr(w, http.StatusBadGateway, "test failed")
		return
	}
	s.Store.UpdateServerStatus(id, "online")
	jsonOK(w, map[string]string{"status": "online"})
}

func (s *Server) getCollector(id string) *metrics.Collector {
	collectorMu.Lock()
	defer collectorMu.Unlock()
	if s.Collectors == nil {
		s.Collectors = make(map[string]*metrics.Collector)
	}
	c, ok := s.Collectors[id]
	if !ok {
		c = metrics.NewCollector()
		s.Collectors[id] = c
	}
	return c
}

func (s *Server) handleMetrics(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	_, client, err := s.connectServer(id)
	if err != nil {
		jsonErr(w, http.StatusBadGateway, "connection failed")
		return
	}
	defer client.Close()
	m, err := s.getCollector(id).Collect(client)
	if err != nil {
		jsonErr(w, http.StatusBadGateway, "metrics failed")
		return
	}
	jsonOK(w, m)
}
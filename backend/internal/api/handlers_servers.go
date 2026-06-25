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
	Group    string `json:"group"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	AuthType string `json:"authType"`
	Credential string `json:"credential"`
	// CredentialID selects a saved credential instead of typing one.
	CredentialID string `json:"credentialId"`
	// SaveAs, when set with a typed credential, also stores it for reuse.
	SaveAs string `json:"saveAs"`
}

// resolveCredential turns the request's credential choice into an encrypted
// value + auth type. A saved credential (CredentialID) wins; otherwise the
// typed credential is encrypted, and optionally saved for reuse.
// ponytail: a server copies the credential value at save time; rotating a saved
// credential later does not retro-update servers (re-select to update).
func (s *Server) resolveCredential(req *serverRequest) (enc, authType string, err error) {
	if req.CredentialID != "" {
		cred, err := s.Store.GetCredential(req.CredentialID)
		if err != nil {
			return "", "", err
		}
		return cred.EncryptedValue, cred.AuthType, nil
	}
	if req.Credential == "" {
		return "", req.AuthType, nil
	}
	enc, err = s.Encryptor.Encrypt(req.Credential)
	if err != nil {
		return "", "", err
	}
	if req.SaveAs != "" {
		_ = s.Store.CreateCredential(&store.Credential{
			ID:             uuid.New().String(),
			Name:           req.SaveAs,
			AuthType:       req.AuthType,
			EncryptedValue: enc,
		})
	}
	return enc, req.AuthType, nil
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
	if req.CredentialID == "" && req.AuthType != "key" && req.AuthType != "password" {
		jsonErr(w, http.StatusBadRequest, "invalid auth type")
		return
	}
	enc, authType, err := s.resolveCredential(&req)
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "credential error: "+err.Error())
		return
	}
	if enc == "" {
		jsonErr(w, http.StatusBadRequest, "credential required")
		return
	}
	srv := &store.Server{
		ID:            uuid.New().String(),
		Label:         req.Label,
		Group:         req.Group,
		Host:          req.Host,
		Port:          req.Port,
		Username:      req.Username,
		AuthType:      authType,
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
	srv.Group = req.Group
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
	if req.CredentialID != "" {
		cred, err := s.Store.GetCredential(req.CredentialID)
		if err != nil {
			jsonErr(w, http.StatusBadRequest, "credential error: "+err.Error())
			return
		}
		srv.EncryptedCred = cred.EncryptedValue
		srv.AuthType = cred.AuthType
	} else if req.Credential != "" {
		enc, err := s.Encryptor.Encrypt(req.Credential)
		if err != nil {
			jsonErr(w, http.StatusInternalServerError, "encrypt failed")
			return
		}
		srv.EncryptedCred = enc
		if req.SaveAs != "" {
			_ = s.Store.CreateCredential(&store.Credential{
				ID:             uuid.New().String(),
				Name:           req.SaveAs,
				AuthType:       srv.AuthType,
				EncryptedValue: enc,
			})
		}
	}
	if err := s.Store.UpdateServer(srv); err != nil {
		jsonErr(w, http.StatusInternalServerError, "update failed")
		return
	}
	s.Store.AddAuditLog("server_update", srv.Label)
	srv.EncryptedCred = ""
	jsonOK(w, srv)
}

// handleDuplicateServer clones a server (new id, " (copy)" label) keeping the
// credential, so fleets that share a key/user only need the host changed.
func (s *Server) handleDuplicateServer(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	src, err := s.Store.GetServer(id)
	if err != nil {
		jsonErr(w, http.StatusNotFound, "not found")
		return
	}
	dup := &store.Server{
		ID:            uuid.New().String(),
		Label:         src.Label + " (copy)",
		Group:         src.Group,
		Host:          src.Host,
		Port:          src.Port,
		Username:      src.Username,
		AuthType:      src.AuthType,
		EncryptedCred: src.EncryptedCred,
		Status:        "unknown",
	}
	if err := s.Store.CreateServer(dup); err != nil {
		jsonErr(w, http.StatusInternalServerError, "duplicate failed")
		return
	}
	s.Store.AddAuditLog("server_duplicate", dup.Label)
	dup.EncryptedCred = ""
	w.WriteHeader(http.StatusCreated)
	jsonOK(w, dup)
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
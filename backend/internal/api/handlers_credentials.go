package api

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/zeof/manages/internal/store"
)

func (s *Server) handleListCredentials(w http.ResponseWriter, r *http.Request) {
	creds, err := s.Store.ListCredentials()
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "list failed")
		return
	}
	if creds == nil {
		creds = []store.Credential{}
	}
	jsonOK(w, creds)
}

func (s *Server) handleCreateCredential(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name     string `json:"name"`
		AuthType string `json:"authType"`
		Value    string `json:"value"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid request")
		return
	}
	if req.Name == "" || req.Value == "" {
		jsonErr(w, http.StatusBadRequest, "name and value required")
		return
	}
	if req.AuthType != "key" && req.AuthType != "password" {
		jsonErr(w, http.StatusBadRequest, "invalid auth type")
		return
	}
	enc, err := s.Encryptor.Encrypt(req.Value)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "encrypt failed")
		return
	}
	cred := &store.Credential{
		ID:             uuid.New().String(),
		Name:           req.Name,
		AuthType:       req.AuthType,
		EncryptedValue: enc,
	}
	if err := s.Store.CreateCredential(cred); err != nil {
		jsonErr(w, http.StatusInternalServerError, "create failed")
		return
	}
	s.Store.AddAuditLog("credential_create", cred.Name)
	cred.EncryptedValue = ""
	w.WriteHeader(http.StatusCreated)
	jsonOK(w, cred)
}

func (s *Server) handleDeleteCredential(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := s.Store.DeleteCredential(id); err != nil {
		jsonErr(w, http.StatusInternalServerError, "delete failed")
		return
	}
	s.Store.AddAuditLog("credential_delete", id)
	jsonOK(w, map[string]string{"status": "deleted"})
}

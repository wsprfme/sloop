package api

import (
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"path"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
)

// fileErrStatus maps SFTP/SSH errors to an HTTP status and a clean message so
// the UI can show why an operation failed (permission denied, not found, etc.)
// instead of a generic "failed".
func fileErrStatus(err error) (int, string) {
	msg := err.Error()
	msg = strings.TrimPrefix(msg, "sftp: ")
	lower := strings.ToLower(msg)
	switch {
	case errors.Is(err, fs.ErrNotExist) || strings.Contains(lower, "not exist") || strings.Contains(lower, "no such file"):
		return http.StatusNotFound, "file or directory not found"
	case errors.Is(err, fs.ErrPermission) || strings.Contains(lower, "permission denied"):
		return http.StatusForbidden, "permission denied"
	case strings.Contains(lower, "path traversal") || strings.Contains(lower, "must be absolute") || strings.Contains(lower, "refusing"):
		return http.StatusBadRequest, msg
	case strings.Contains(lower, "connection") || strings.Contains(lower, "dial") || strings.Contains(lower, "ssh"):
		return http.StatusBadGateway, "connection failed"
	default:
		return http.StatusBadGateway, msg
	}
}

func (s *Server) handleListFiles(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	dirPath := r.URL.Query().Get("path")
	if dirPath == "" {
		dirPath = "/"
	}
	_, client, err := s.connectServer(id)
	if err != nil {
		jsonErr(w, http.StatusBadGateway, "connection failed")
		return
	}
	defer client.Close()
	files, err := s.SFTP.List(client, dirPath)
	if err != nil {
		code, msg := fileErrStatus(err)
		jsonErr(w, code, msg)
		return
	}
	if files == nil {
		jsonOK(w, map[string]interface{}{"path": dirPath, "files": []any{}})
		return
	}
	jsonOK(w, map[string]interface{}{"path": dirPath, "files": files})
}

func (s *Server) handleDownloadFile(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	filePath := r.URL.Query().Get("path")
	if filePath == "" {
		jsonErr(w, http.StatusBadRequest, "path required")
		return
	}
	_, client, err := s.connectServer(id)
	if err != nil {
		jsonErr(w, http.StatusBadGateway, "connection failed")
		return
	}
	defer client.Close()
	reader, info, err := s.SFTP.Download(client, filePath)
	if err != nil {
		code, msg := fileErrStatus(err)
		jsonErr(w, code, msg)
		return
	}
	defer reader.Close()
	w.Header().Set("Content-Disposition", "attachment; filename="+strconv.Quote(path.Base(filePath)))
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", strconv.FormatInt(info.Size(), 10))
	io.Copy(w, reader)
}

func (s *Server) handleUploadFile(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid form")
		return
	}
	destPath := r.FormValue("path")
	file, header, err := r.FormFile("file")
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "file required")
		return
	}
	defer file.Close()
	if destPath == "" {
		destPath = "/" + header.Filename
	}
	_, client, err := s.connectServer(id)
	if err != nil {
		jsonErr(w, http.StatusBadGateway, "connection failed")
		return
	}
	defer client.Close()
	if err := s.SFTP.Upload(client, destPath, file, header.Size); err != nil {
		code, msg := fileErrStatus(err)
		jsonErr(w, code, msg)
		return
	}
	jsonOK(w, map[string]string{"status": "uploaded", "path": destPath})
}

func (s *Server) handleMkdir(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var body struct {
		Path string `json:"path"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid request")
		return
	}
	_, client, err := s.connectServer(id)
	if err != nil {
		jsonErr(w, http.StatusBadGateway, "connection failed")
		return
	}
	defer client.Close()
	if err := s.SFTP.Mkdir(client, body.Path); err != nil {
		code, msg := fileErrStatus(err)
		jsonErr(w, code, msg)
		return
	}
	jsonOK(w, map[string]string{"status": "created"})
}

func (s *Server) handleDeleteFile(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	target := r.URL.Query().Get("path")
	if target == "" {
		jsonErr(w, http.StatusBadRequest, "path required")
		return
	}
	_, client, err := s.connectServer(id)
	if err != nil {
		jsonErr(w, http.StatusBadGateway, "connection failed")
		return
	}
	defer client.Close()
	if err := s.SFTP.Delete(client, target); err != nil {
		code, msg := fileErrStatus(err)
		jsonErr(w, code, msg)
		return
	}
	jsonOK(w, map[string]string{"status": "deleted"})
}

func (s *Server) handleRenameFile(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var body struct {
		OldPath string `json:"oldPath"`
		NewPath string `json:"newPath"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid request")
		return
	}
	_, client, err := s.connectServer(id)
	if err != nil {
		jsonErr(w, http.StatusBadGateway, "connection failed")
		return
	}
	defer client.Close()
	if err := s.SFTP.Rename(client, body.OldPath, body.NewPath); err != nil {
		code, msg := fileErrStatus(err)
		jsonErr(w, code, msg)
		return
	}
	jsonOK(w, map[string]string{"status": "renamed"})
}
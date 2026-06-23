package store

import (
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

type Server struct {
	ID               string    `json:"id"`
	Label            string    `json:"label"`
	Host             string    `json:"host"`
	Port             int       `json:"port"`
	Username         string    `json:"username"`
	AuthType         string    `json:"authType"` // "key" or "password"
	EncryptedCred    string    `json:"-"`
	HostKeyFP        string    `json:"hostKeyFingerprint,omitempty"`
	Status           string    `json:"status"` // "online", "offline", "unknown"
	CreatedAt        time.Time `json:"createdAt"`
	UpdatedAt        time.Time `json:"updatedAt"`
}

type AuditLog struct {
	ID        int64     `json:"id"`
	Action    string    `json:"action"`
	Detail    string    `json:"detail"`
	CreatedAt time.Time `json:"createdAt"`
}

func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path+"?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)")
	if err != nil {
		return nil, err
	}
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) migrate() error {
	schema := `
CREATE TABLE IF NOT EXISTS servers (
    id TEXT PRIMARY KEY,
    label TEXT NOT NULL,
    host TEXT NOT NULL,
    port INTEGER NOT NULL DEFAULT 22,
    username TEXT NOT NULL,
    auth_type TEXT NOT NULL,
    encrypted_cred TEXT NOT NULL DEFAULT '',
    host_key_fp TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'unknown',
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL
);
CREATE TABLE IF NOT EXISTS audit_logs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    action TEXT NOT NULL,
    detail TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL
);
`
	_, err := s.db.Exec(schema)
	return err
}

func (s *Store) ListServers() ([]Server, error) {
	rows, err := s.db.Query(`SELECT id, label, host, port, username, auth_type, encrypted_cred, host_key_fp, status, created_at, updated_at FROM servers ORDER BY label`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Server
	for rows.Next() {
		var srv Server
		if err := rows.Scan(&srv.ID, &srv.Label, &srv.Host, &srv.Port, &srv.Username, &srv.AuthType, &srv.EncryptedCred, &srv.HostKeyFP, &srv.Status, &srv.CreatedAt, &srv.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, srv)
	}
	return out, rows.Err()
}

func (s *Store) GetServer(id string) (*Server, error) {
	var srv Server
	err := s.db.QueryRow(`SELECT id, label, host, port, username, auth_type, encrypted_cred, host_key_fp, status, created_at, updated_at FROM servers WHERE id = ?`, id).
		Scan(&srv.ID, &srv.Label, &srv.Host, &srv.Port, &srv.Username, &srv.AuthType, &srv.EncryptedCred, &srv.HostKeyFP, &srv.Status, &srv.CreatedAt, &srv.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("server not found")
	}
	if err != nil {
		return nil, err
	}
	return &srv, nil
}

func (s *Store) CreateServer(srv *Server) error {
	now := time.Now().UTC()
	srv.CreatedAt = now
	srv.UpdatedAt = now
	if srv.Status == "" {
		srv.Status = "unknown"
	}
	_, err := s.db.Exec(`INSERT INTO servers (id, label, host, port, username, auth_type, encrypted_cred, host_key_fp, status, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		srv.ID, srv.Label, srv.Host, srv.Port, srv.Username, srv.AuthType, srv.EncryptedCred, srv.HostKeyFP, srv.Status, srv.CreatedAt, srv.UpdatedAt)
	return err
}

func (s *Store) UpdateServer(srv *Server) error {
	srv.UpdatedAt = time.Now().UTC()
	_, err := s.db.Exec(`UPDATE servers SET label=?, host=?, port=?, username=?, auth_type=?, encrypted_cred=?, host_key_fp=?, status=?, updated_at=? WHERE id=?`,
		srv.Label, srv.Host, srv.Port, srv.Username, srv.AuthType, srv.EncryptedCred, srv.HostKeyFP, srv.Status, srv.UpdatedAt, srv.ID)
	return err
}

func (s *Store) DeleteServer(id string) error {
	_, err := s.db.Exec(`DELETE FROM servers WHERE id = ?`, id)
	return err
}

func (s *Store) UpdateServerStatus(id, status string) error {
	_, err := s.db.Exec(`UPDATE servers SET status=?, updated_at=? WHERE id=?`, status, time.Now().UTC(), id)
	return err
}

func (s *Store) UpdateHostKeyFP(id, fp string) error {
	_, err := s.db.Exec(`UPDATE servers SET host_key_fp=?, updated_at=? WHERE id=?`, fp, time.Now().UTC(), id)
	return err
}

func (s *Store) AddAuditLog(action, detail string) error {
	_, err := s.db.Exec(`INSERT INTO audit_logs (action, detail, created_at) VALUES (?, ?, ?)`, action, detail, time.Now().UTC())
	return err
}

func (s *Store) ListAuditLogs(limit int) ([]AuditLog, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := s.db.Query(`SELECT id, action, detail, created_at FROM audit_logs ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AuditLog
	for rows.Next() {
		var l AuditLog
		if err := rows.Scan(&l.ID, &l.Action, &l.Detail, &l.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}
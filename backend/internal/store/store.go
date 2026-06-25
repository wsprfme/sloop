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
	Group            string    `json:"group"`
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

// Credential is a reusable SSH credential (password or private key) that can be
// selected when creating/editing servers, so users don't re-type shared keys.
type Credential struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	AuthType       string    `json:"authType"`
	EncryptedValue string    `json:"-"`
	CreatedAt      time.Time `json:"createdAt"`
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
    group_name TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL
);
CREATE TABLE IF NOT EXISTS credentials (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    auth_type TEXT NOT NULL,
    encrypted_value TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL
);
CREATE TABLE IF NOT EXISTS audit_logs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    action TEXT NOT NULL,
    detail TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL
);
`
	if _, err := s.db.Exec(schema); err != nil {
		return err
	}
	// Additive migrations so existing databases upgrade in place.
	return s.addColumnIfMissing("servers", "group_name", "TEXT NOT NULL DEFAULT ''")
}

// addColumnIfMissing adds a column only when it doesn't already exist, making
// startup migrations idempotent across upgrades.
func (s *Store) addColumnIfMissing(table, column, definition string) error {
	rows, err := s.db.Query(fmt.Sprintf("PRAGMA table_info(%s)", table))
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var cid, notnull, pk int
		var name, ctype string
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			return err
		}
		if name == column {
			return nil // already present
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	_, err = s.db.Exec(fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s", table, column, definition))
	return err
}

func (s *Store) ListServers() ([]Server, error) {
	rows, err := s.db.Query(`SELECT id, label, host, port, username, auth_type, encrypted_cred, host_key_fp, status, group_name, created_at, updated_at FROM servers ORDER BY group_name, label`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Server
	for rows.Next() {
		var srv Server
		if err := rows.Scan(&srv.ID, &srv.Label, &srv.Host, &srv.Port, &srv.Username, &srv.AuthType, &srv.EncryptedCred, &srv.HostKeyFP, &srv.Status, &srv.Group, &srv.CreatedAt, &srv.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, srv)
	}
	return out, rows.Err()
}

func (s *Store) GetServer(id string) (*Server, error) {
	var srv Server
	err := s.db.QueryRow(`SELECT id, label, host, port, username, auth_type, encrypted_cred, host_key_fp, status, group_name, created_at, updated_at FROM servers WHERE id = ?`, id).
		Scan(&srv.ID, &srv.Label, &srv.Host, &srv.Port, &srv.Username, &srv.AuthType, &srv.EncryptedCred, &srv.HostKeyFP, &srv.Status, &srv.Group, &srv.CreatedAt, &srv.UpdatedAt)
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
	_, err := s.db.Exec(`INSERT INTO servers (id, label, host, port, username, auth_type, encrypted_cred, host_key_fp, status, group_name, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		srv.ID, srv.Label, srv.Host, srv.Port, srv.Username, srv.AuthType, srv.EncryptedCred, srv.HostKeyFP, srv.Status, srv.Group, srv.CreatedAt, srv.UpdatedAt)
	return err
}

func (s *Store) UpdateServer(srv *Server) error {
	srv.UpdatedAt = time.Now().UTC()
	_, err := s.db.Exec(`UPDATE servers SET label=?, host=?, port=?, username=?, auth_type=?, encrypted_cred=?, host_key_fp=?, status=?, group_name=?, updated_at=? WHERE id=?`,
		srv.Label, srv.Host, srv.Port, srv.Username, srv.AuthType, srv.EncryptedCred, srv.HostKeyFP, srv.Status, srv.Group, srv.UpdatedAt, srv.ID)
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

// --- Credentials ---

func (s *Store) ListCredentials() ([]Credential, error) {
	rows, err := s.db.Query(`SELECT id, name, auth_type, created_at FROM credentials ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Credential
	for rows.Next() {
		var c Credential
		if err := rows.Scan(&c.ID, &c.Name, &c.AuthType, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) GetCredential(id string) (*Credential, error) {
	var c Credential
	err := s.db.QueryRow(`SELECT id, name, auth_type, encrypted_value, created_at FROM credentials WHERE id = ?`, id).
		Scan(&c.ID, &c.Name, &c.AuthType, &c.EncryptedValue, &c.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("credential not found")
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (s *Store) CreateCredential(c *Credential) error {
	c.CreatedAt = time.Now().UTC()
	_, err := s.db.Exec(`INSERT INTO credentials (id, name, auth_type, encrypted_value, created_at) VALUES (?, ?, ?, ?, ?)`,
		c.ID, c.Name, c.AuthType, c.EncryptedValue, c.CreatedAt)
	return err
}

func (s *Store) DeleteCredential(id string) error {
	_, err := s.db.Exec(`DELETE FROM credentials WHERE id = ?`, id)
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
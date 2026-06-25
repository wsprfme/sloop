package store

import (
	"path/filepath"
	"testing"
)

func TestMigrateIdempotentAndCredentials(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")

	// First open creates the schema.
	st, err := Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	// A server uses the new group_name column.
	srv := &Server{ID: "s1", Label: "web", Group: "prod", Host: "h", Port: 22, Username: "root", AuthType: "password", EncryptedCred: "x"}
	if err := st.CreateServer(srv); err != nil {
		t.Fatalf("create server: %v", err)
	}
	st.Close()

	// Re-open: migrate() must run again without error (idempotent ALTER).
	st2, err := Open(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer st2.Close()

	got, err := st2.GetServer("s1")
	if err != nil {
		t.Fatalf("get server: %v", err)
	}
	if got.Group != "prod" {
		t.Fatalf("group not persisted: %q", got.Group)
	}

	// Credentials: list never exposes the secret value; get does.
	cred := &Credential{ID: "c1", Name: "aws-key", AuthType: "key", EncryptedValue: "secret"}
	if err := st2.CreateCredential(cred); err != nil {
		t.Fatalf("create credential: %v", err)
	}
	list, err := st2.ListCredentials()
	if err != nil || len(list) != 1 {
		t.Fatalf("list credentials: %v len=%d", err, len(list))
	}
	if list[0].EncryptedValue != "" {
		t.Fatalf("list must not expose encrypted value")
	}
	full, err := st2.GetCredential("c1")
	if err != nil || full.EncryptedValue != "secret" {
		t.Fatalf("get credential value: %v %q", err, full.EncryptedValue)
	}
	if err := st2.DeleteCredential("c1"); err != nil {
		t.Fatalf("delete credential: %v", err)
	}
	if list, _ := st2.ListCredentials(); len(list) != 0 {
		t.Fatalf("credential not deleted")
	}
}

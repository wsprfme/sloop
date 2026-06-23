package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/zeof/manages/internal/api"
	"github.com/zeof/manages/internal/auth"
	"github.com/zeof/manages/internal/crypto"
	"github.com/zeof/manages/internal/metrics"
	"github.com/zeof/manages/internal/process"
	sftphandler "github.com/zeof/manages/internal/sftp"
	"github.com/zeof/manages/internal/store"
	"github.com/zeof/manages/internal/terminal"
)

func main() {
	dbPath := os.Getenv("DATABASE_PATH")
	if dbPath == "" {
		dbPath = "./data/manages.db"
	}
	if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
		log.Fatal(err)
	}

	st, err := store.Open(dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer st.Close()

	authSvc, err := auth.NewFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	encKey := os.Getenv("ENCRYPTION_KEY")
	if encKey == "" {
		log.Fatal("ENCRYPTION_KEY is required")
	}
	encryptor, err := crypto.NewEncryptor(encKey)
	if err != nil {
		log.Fatal(err)
	}

	srv := &api.Server{
		Auth:       authSvc,
		Store:      st,
		Encryptor:  encryptor,
		Metrics:    metrics.NewCollector(),
		Process:    process.NewManager(),
		SFTP:       sftphandler.NewHandler(),
		Collectors: make(map[string]*metrics.Collector),
	}

	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	termSessions := terminal.NewSessionManager()

	log.Printf("backend listening on %s", addr)
	if err := http.ListenAndServe(addr, api.NewRouter(srv, termSessions)); err != nil {
		log.Fatal(err)
	}
}
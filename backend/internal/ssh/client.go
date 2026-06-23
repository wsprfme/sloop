package ssh

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net"
	"time"

	"github.com/pkg/sftp"
	gossh "golang.org/x/crypto/ssh"
	"github.com/zeof/manages/internal/store"
)

type Client struct {
	conn *gossh.Client
}

type Config struct {
	Host       string
	Port       int
	Username   string
	AuthType   string
	Credential string
	HostKeyFP  string
	OnNewHost  func(fp string) error
}

func Fingerprint(key gossh.PublicKey) string {
	h := sha256.Sum256(key.Marshal())
	return "SHA256:" + hex.EncodeToString(h[:])
}

func Dial(cfg Config) (*Client, error) {
	var auth []gossh.AuthMethod
	switch cfg.AuthType {
	case "key":
		signer, err := gossh.ParsePrivateKey([]byte(cfg.Credential))
		if err != nil {
			return nil, fmt.Errorf("parse private key: %w", err)
		}
		auth = append(auth, gossh.PublicKeys(signer))
	case "password":
		auth = append(auth, gossh.Password(cfg.Credential))
	default:
		return nil, fmt.Errorf("unknown auth type: %s", cfg.AuthType)
	}

	sshCfg := &gossh.ClientConfig{
		User:            cfg.Username,
		Auth:            auth,
		HostKeyCallback: hostKeyCallback(cfg.HostKeyFP, cfg.OnNewHost),
		Timeout:         15 * time.Second,
	}

	addr := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)
	conn, err := gossh.Dial("tcp", addr, sshCfg)
	if err != nil {
		return nil, err
	}
	return &Client{conn: conn}, nil
}

func DialServer(srv *store.Server, cred string, onNewHost func(fp string) error) (*Client, error) {
	return Dial(Config{
		Host:       srv.Host,
		Port:       srv.Port,
		Username:   srv.Username,
		AuthType:   srv.AuthType,
		Credential: cred,
		HostKeyFP:  srv.HostKeyFP,
		OnNewHost:  onNewHost,
	})
}

func hostKeyCallback(expectedFP string, onNew func(string) error) gossh.HostKeyCallback {
	return func(hostname string, remote net.Addr, key gossh.PublicKey) error {
		fp := Fingerprint(key)
		if expectedFP == "" {
			if onNew != nil {
				return onNew(fp)
			}
			return nil
		}
		if fp != expectedFP {
			return fmt.Errorf("host key mismatch: got %s expected %s", fp, expectedFP)
		}
		return nil
	}
}

func (c *Client) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

func (c *Client) Test() error {
	sess, err := c.conn.NewSession()
	if err != nil {
		return err
	}
	defer sess.Close()
	return sess.Run("echo ok")
}

func (c *Client) Run(command string) (string, error) {
	sess, err := c.conn.NewSession()
	if err != nil {
		return "", err
	}
	defer sess.Close()
	var buf bytes.Buffer
	sess.Stdout = &buf
	sess.Stderr = &buf
	if err := sess.Run(command); err != nil {
		return buf.String(), err
	}
	return buf.String(), nil
}

func (c *Client) NewSession() (*gossh.Session, error) {
	return c.conn.NewSession()
}

func (c *Client) SFTP() (*sftp.Client, error) {
	return sftp.NewClient(c.conn)
}

func (c *Client) Raw() *gossh.Client {
	return c.conn
}
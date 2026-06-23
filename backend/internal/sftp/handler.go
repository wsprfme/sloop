package sftp

import (
	"fmt"
	"io"
	"os"
	"path"
	"strings"
	"time"

	"github.com/pkg/sftp"
	"github.com/zeof/manages/internal/process"
	"github.com/zeof/manages/internal/ssh"
)

type FileEntry struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	Size    int64  `json:"size"`
	IsDir   bool   `json:"isDir"`
	ModTime string `json:"modTime"`
	Mode    string `json:"mode"`
}

type Handler struct{}

func NewHandler() *Handler {
	return &Handler{}
}

func (h *Handler) connect(client *ssh.Client) (*sftp.Client, error) {
	return client.SFTP()
}

func (h *Handler) List(client *ssh.Client, dirPath string) ([]FileEntry, error) {
	safe, err := process.SanitizePath(dirPath)
	if err != nil {
		return nil, err
	}
	sftpClient, err := h.connect(client)
	if err != nil {
		return nil, err
	}
	defer sftpClient.Close()

	entries, err := sftpClient.ReadDir(safe)
	if err != nil {
		return nil, err
	}

	var files []FileEntry
	for _, e := range entries {
		files = append(files, FileEntry{
			Name:    e.Name(),
			Path:    path.Join(safe, e.Name()),
			Size:    e.Size(),
			IsDir:   e.IsDir(),
			ModTime: e.ModTime().Format(time.RFC3339),
			Mode:    e.Mode().String(),
		})
	}
	return files, nil
}

func (h *Handler) Download(client *ssh.Client, filePath string) (io.ReadCloser, os.FileInfo, error) {
	safe, err := process.SanitizePath(filePath)
	if err != nil {
		return nil, nil, err
	}
	sftpClient, err := h.connect(client)
	if err != nil {
		return nil, nil, err
	}
	f, err := sftpClient.Open(safe)
	if err != nil {
		sftpClient.Close()
		return nil, nil, err
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		sftpClient.Close()
		return nil, nil, err
	}
	if info.IsDir() {
		f.Close()
		sftpClient.Close()
		return nil, nil, fmt.Errorf("cannot download a directory")
	}
	return &readCloser{Reader: f, file: f, sftp: sftpClient}, info, nil
}

type readCloser struct {
	io.Reader
	file io.Closer
	sftp *sftp.Client
}

func (r *readCloser) Close() error {
	r.file.Close()
	return r.sftp.Close()
}

func (h *Handler) Upload(client *ssh.Client, destPath string, src io.Reader, size int64) error {
	safe, err := process.SanitizePath(destPath)
	if err != nil {
		return err
	}
	sftpClient, err := h.connect(client)
	if err != nil {
		return err
	}
	defer sftpClient.Close()

	dir := path.Dir(safe)
	if err := sftpClient.MkdirAll(dir); err != nil {
		return err
	}
	f, err := sftpClient.Create(safe)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = io.Copy(f, src)
	return err
}

func (h *Handler) Mkdir(client *ssh.Client, dirPath string) error {
	safe, err := process.SanitizePath(dirPath)
	if err != nil {
		return err
	}
	sftpClient, err := h.connect(client)
	if err != nil {
		return err
	}
	defer sftpClient.Close()
	return sftpClient.Mkdir(safe)
}

func (h *Handler) Delete(client *ssh.Client, targetPath string) error {
	safe, err := process.SanitizePath(targetPath)
	if err != nil {
		return err
	}
	if safe == "/" {
		return fmt.Errorf("refusing to delete root")
	}
	sftpClient, err := h.connect(client)
	if err != nil {
		return err
	}
	defer sftpClient.Close()

	info, err := sftpClient.Stat(safe)
	if err != nil {
		return err
	}
	if info.IsDir() {
		return removeDirRecursive(sftpClient, safe)
	}
	return sftpClient.Remove(safe)
}

// removeDirRecursive deletes a directory and all of its contents, so deleting a
// non-empty folder works like a real file manager.
func removeDirRecursive(c *sftp.Client, dir string) error {
	entries, err := c.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		child := path.Join(dir, e.Name())
		if e.IsDir() {
			if err := removeDirRecursive(c, child); err != nil {
				return err
			}
		} else if err := c.Remove(child); err != nil {
			return err
		}
	}
	return c.RemoveDirectory(dir)
}

func (h *Handler) Rename(client *ssh.Client, oldPath, newPath string) error {
	oldSafe, err := process.SanitizePath(oldPath)
	if err != nil {
		return err
	}
	newSafe, err := process.SanitizePath(newPath)
	if err != nil {
		return err
	}
	if strings.HasPrefix(newSafe, oldSafe+"/") {
		return fmt.Errorf("invalid rename target")
	}
	sftpClient, err := h.connect(client)
	if err != nil {
		return err
	}
	defer sftpClient.Close()
	return sftpClient.Rename(oldSafe, newSafe)
}
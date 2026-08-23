package platform

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"mime"
	"os"
	"path/filepath"
	"strings"
)

var ErrFileRejected = errors.New("file rejected")

type FilePolicy struct {
	Root       string
	MaxBytes   int64
	Extensions map[string]bool
	MIME       map[string]bool
}
type StoredFile struct {
	Path   string
	Digest string
	Bytes  int64
}

func (p FilePolicy) Store(name, contentType string, src io.Reader) (StoredFile, error) {
	if filepath.Base(name) != name || !p.Extensions[strings.ToLower(filepath.Ext(name))] || !p.MIME[contentType] {
		return StoredFile{}, ErrFileRejected
	}
	if p.Root == "" {
		return StoredFile{}, ErrFileRejected
	}
	if err := os.MkdirAll(p.Root, 0750); err != nil {
		return StoredFile{}, err
	}
	data, err := io.ReadAll(io.LimitReader(src, p.MaxBytes+1))
	if err != nil {
		return StoredFile{}, err
	}
	if int64(len(data)) > p.MaxBytes {
		return StoredFile{}, ErrFileRejected
	}
	hash := sha256.Sum256(data)
	digest := hex.EncodeToString(hash[:])
	path := filepath.Join(p.Root, digest+filepath.Ext(name))
	if err := os.WriteFile(path, data, 0600); err != nil {
		return StoredFile{}, err
	}
	return StoredFile{Path: path, Digest: digest, Bytes: int64(len(data))}, nil
}
func AllowedMIME(ext string) string { return mime.TypeByExtension(ext) }

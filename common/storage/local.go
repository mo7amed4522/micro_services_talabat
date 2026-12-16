package storage

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

type LocalStore struct {
	root      string
	publicURL string
}

func NewLocal(root, publicURL string) (*LocalStore, error) {
	if root == "" {
		root = "./upload"
	}
	if err := os.MkdirAll(root, 0o750); err != nil {
		return nil, err
	}
	return &LocalStore{root: root, publicURL: strings.TrimRight(publicURL, "/")}, nil
}

func (s *LocalStore) Put(ctx context.Context, key, contentType string, reader io.Reader) (*Object, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	clean, err := safeObjectKey(key)
	if err != nil {
		return nil, err
	}
	path := filepath.Join(s.root, clean)
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return nil, err
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o640)
	if err != nil {
		return nil, err
	}
	size, copyErr := io.Copy(file, reader)
	closeErr := file.Close()
	if copyErr != nil {
		return nil, copyErr
	}
	if closeErr != nil {
		return nil, closeErr
	}
	return &Object{Key: clean, URL: s.URL(clean), MimeType: contentType, Size: size}, nil
}

func (s *LocalStore) Get(ctx context.Context, key string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	clean, err := safeObjectKey(key)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(filepath.Join(s.root, clean))
}

func (s *LocalStore) Delete(ctx context.Context, key string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	clean, err := safeObjectKey(key)
	if err != nil {
		return err
	}
	return os.Remove(filepath.Join(s.root, clean))
}

func (s *LocalStore) URL(key string) string {
	clean, err := safeObjectKey(key)
	if err != nil {
		return ""
	}
	if s.publicURL == "" {
		return "/" + strings.TrimPrefix(clean, "/")
	}
	return s.publicURL + "/" + url.PathEscape(strings.TrimPrefix(clean, "/"))
}

func safeObjectKey(key string) (string, error) {
	key = strings.ReplaceAll(strings.TrimSpace(key), "\\", "/")
	if key == "" || strings.Contains(key, "\x00") {
		return "", fmt.Errorf("invalid object key")
	}
	clean := filepath.Clean(filepath.FromSlash(key))
	if clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(os.PathSeparator)) {
		return "", fmt.Errorf("invalid object key")
	}
	return clean, nil
}

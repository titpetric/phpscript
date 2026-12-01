package archive

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// Meta is the validator record kept beside a cached archive.
type Meta struct {
	Reference    string `json:"reference"`
	ETag         string `json:"etag"`
	LastModified string `json:"last_modified"`
	Digest       string `json:"digest"`
}

// CachePaths returns the body and metadata paths a reference caches to.
func CachePaths(reference string) (body, meta string, err error) {
	root, err := os.UserCacheDir()
	if err != nil {
		return "", "", err
	}
	base := filepath.Join(root, "phpscript", "archive", filepath.FromSlash(reference))
	return base + ".tgz", base + ".json", nil
}

// LoadMeta reads the validator record, reporting false when absent.
func LoadMeta(path string) (Meta, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Meta{}, false
	}
	var meta Meta
	if err := json.Unmarshal(data, &meta); err != nil {
		return Meta{}, false
	}
	return meta, true
}

// SaveMeta writes the validator record.
func SaveMeta(path string, meta Meta) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.Marshal(meta)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// SaveBody writes the fetched archive into the user cache.
func SaveBody(path string, body []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, body, 0o644)
}

// LoadBody reads a cached archive, reporting false when absent.
func LoadBody(path string) ([]byte, bool) {
	body, err := os.ReadFile(path)
	if err != nil || errors.Is(err, fs.ErrNotExist) {
		return nil, false
	}
	return body, true
}

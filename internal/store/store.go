// Package store persists submitted crypto-BOM reports.
// v0: file store. Postgres implementation lands with the server deployment.
package store

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/rahulbakkatatla/crypto-audit/internal/model"
)

type Store interface {
	Save(r model.Report) (string, error)
	Get(id string) (model.Report, error)
	List() ([]string, error)
}

type FileStore struct{ Dir string }

func NewFileStore(dir string) (*FileStore, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}
	return &FileStore{Dir: dir}, nil
}

func (s *FileStore) Save(r model.Report) (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	id := hex.EncodeToString(b)
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "", err
	}
	return id, os.WriteFile(filepath.Join(s.Dir, id+".json"), data, 0644)
}

func (s *FileStore) Get(id string) (model.Report, error) {
	var r model.Report
	data, err := os.ReadFile(filepath.Join(s.Dir, id+".json"))
	if err != nil {
		return r, err
	}
	return r, json.Unmarshal(data, &r)
}

func (s *FileStore) List() ([]string, error) {
	entries, err := os.ReadDir(s.Dir)
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, e := range entries {
		if filepath.Ext(e.Name()) == ".json" {
			ids = append(ids, e.Name()[:len(e.Name())-5])
		}
	}
	return ids, nil
}

var _ Store = (*FileStore)(nil)

func ErrNotFound(id string) error { return fmt.Errorf("scan %s not found", id) }

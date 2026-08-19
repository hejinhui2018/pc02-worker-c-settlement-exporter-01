package batch

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"wogo.local/settlementexporter/internal/errors"
	"wogo.local/settlementexporter/internal/model"
	"wogo.local/settlementexporter/internal/paths"
	"wogo.local/settlementexporter/internal/storage"
)

type Store struct {
	root string
	mu   sync.Mutex
}

func Open(root string) (*Store, error) {
	if err := storage.EnsureDir(filepath.Join(root, "batches")); err != nil {
		return nil, err
	}
	return &Store{root: root}, nil
}

func (s *Store) Create(batch model.Batch) (model.Batch, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if strings.TrimSpace(batch.ID) == "" {
		return model.Batch{}, fmt.Errorf("batch id is required")
	}
	if err := storage.EnsureDir(paths.BatchDir(s.root, batch.ID)); err != nil {
		return model.Batch{}, err
	}
	now := time.Now().UTC()
	batch.Status = model.BatchPending
	batch.CreatedAt = now
	batch.UpdatedAt = now
	if batch.NextOffset == 0 {
		batch.NextOffset = batch.StartOffset
	}
	if err := storage.WriteJSONAtomic(paths.BatchFile(s.root, batch.ID), batch); err != nil {
		return model.Batch{}, err
	}
	return batch, nil
}

func (s *Store) Load(batchID string) (model.Batch, error) {
	var batch model.Batch
	if err := storage.ReadJSON(paths.BatchFile(s.root, batchID), &batch); err != nil {
		if os.IsNotExist(err) {
			return model.Batch{}, fmt.Errorf("%w: batch %s", errors.ErrNotFound, batchID)
		}
		return model.Batch{}, err
	}
	return batch, nil
}

func (s *Store) Save(batch model.Batch) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	batch.UpdatedAt = time.Now().UTC()
	return storage.WriteJSONAtomic(paths.BatchFile(s.root, batch.ID), batch)
}

func (s *Store) Update(batchID string, fn func(*model.Batch) error) (model.Batch, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	batch, err := s.Load(batchID)
	if err != nil {
		return model.Batch{}, err
	}
	if err := fn(&batch); err != nil {
		return model.Batch{}, err
	}
	batch.UpdatedAt = time.Now().UTC()
	if err := storage.WriteJSONAtomic(paths.BatchFile(s.root, batch.ID), batch); err != nil {
		return model.Batch{}, err
	}
	return batch, nil
}

func (s *Store) List() ([]model.Batch, error) {
	pattern := filepath.Join(s.root, "batches", "*", "batch.json")
	files, err := filepath.Glob(pattern)
	if err != nil {
		return nil, err
	}
	out := make([]model.Batch, 0, len(files))
	for _, file := range files {
		var batch model.Batch
		if err := storage.ReadJSON(file, &batch); err != nil {
			return nil, err
		}
		out = append(out, batch)
	}
	return out, nil
}

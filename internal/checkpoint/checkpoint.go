package checkpoint

import (
	"time"

	"wogo.local/settlementexporter/internal/model"
	"wogo.local/settlementexporter/internal/paths"
	"wogo.local/settlementexporter/internal/storage"
)

type Store struct {
	root string
}

func Open(root string) *Store { return &Store{root: root} }

func (s *Store) Load(batchID string, startOffset int64) (model.Checkpoint, error) {
	var cp model.Checkpoint
	if err := storage.ReadOptionalJSON(paths.CheckpointFile(s.root, batchID), &cp); err != nil {
		return model.Checkpoint{}, err
	}
	if cp.BatchID == "" {
		cp = model.Checkpoint{BatchID: batchID, NextOffset: startOffset, UpdatedAt: time.Now().UTC()}
	}
	if cp.NextOffset == 0 && startOffset > 0 {
		cp.NextOffset = startOffset
	}
	return cp, nil
}

func (s *Store) Save(cp model.Checkpoint) error {
	cp.UpdatedAt = time.Now().UTC()
	return storage.WriteJSONAtomic(paths.CheckpointFile(s.root, cp.BatchID), cp)
}

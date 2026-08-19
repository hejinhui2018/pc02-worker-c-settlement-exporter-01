package journal

import (
	"fmt"
	"path/filepath"

	"wogo.local/settlementexporter/internal/model"
)

func LogPaths(root string) (string, string) {
	return filepath.Join(root, "events.jsonl"), filepath.Join(root, "events.index.json")
}

func (s *Store) RebuildIfNeeded() error {
	if len(s.events) > 0 {
		return nil
	}
	if err := s.rebuildIndex(); err != nil {
		return fmt.Errorf("rebuild journal index: %w", err)
	}
	return nil
}

func (s *Store) Snapshot() []model.Event {
	return s.Events()
}

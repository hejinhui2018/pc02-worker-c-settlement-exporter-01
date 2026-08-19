package journal

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"wogo.local/settlementexporter/internal/errors"
	"wogo.local/settlementexporter/internal/model"
	"wogo.local/settlementexporter/internal/storage"
	"wogo.local/settlementexporter/internal/validate"
)

type Store struct {
	root      string
	mu        sync.Mutex
	events    []model.Event
	indexPath string
	logPath   string
}

func Open(root string) (*Store, error) {
	s := &Store{
		root:      root,
		indexPath: filepath.Join(root, "events.index.json"),
		logPath:   filepath.Join(root, "events.jsonl"),
	}
	if err := storage.EnsureDir(root); err != nil {
		return nil, err
	}
	if err := s.loadIndex(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) loadIndex() error {
	var events []model.Event
	if err := storage.ReadOptionalJSON(s.indexPath, &events); err != nil {
		return err
	}
	if events == nil {
		events = make([]model.Event, 0)
	}
	s.events = events
	if len(events) == 0 {
		return nil
	}
	return nil
}

func (s *Store) rebuildIndex() error {
	events := make([]model.Event, 0, 32)
	err := storage.ReadLines(s.logPath, func(line []byte) error {
		var e model.Event
		if err := json.Unmarshal(line, &e); err != nil {
			return fmt.Errorf("%w: %v", errors.ErrJournalCorrupt, err)
		}
		events = append(events, e)
		return nil
	})
	if err != nil {
		return err
	}
	if err := storage.WriteJSONAtomic(s.indexPath, events); err != nil {
		return err
	}
	s.events = events
	return nil
}

func (s *Store) Count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.events)
}

func (s *Store) LastOffset() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.events) == 0 {
		return -1
	}
	return s.events[len(s.events)-1].Offset
}

func (s *Store) Append(event model.Event) (model.Event, error) {
	if err := validate.Event(event); err != nil {
		return model.Event{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	event.Offset = int64(len(s.events))
	data, err := json.Marshal(event)
	if err != nil {
		return model.Event{}, err
	}
	if err := storage.AppendLine(s.logPath, data); err != nil {
		return model.Event{}, err
	}
	s.events = append(s.events, event)
	if err := storage.WriteJSONAtomic(s.indexPath, s.events); err != nil {
		return model.Event{}, err
	}
	return event, nil
}

func (s *Store) Page(start int64, limit int) ([]model.Event, error) {
	if start < 0 {
		return nil, fmt.Errorf("invalid start offset")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if int(start) >= len(s.events) {
		return nil, nil
	}
	if limit <= 0 {
		limit = 1
	}
	end := int(start) + limit
	if end > len(s.events) {
		end = len(s.events)
	}
	out := make([]model.Event, end-int(start))
	copy(out, s.events[int(start):end])
	return out, nil
}

func (s *Store) Events() []model.Event {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]model.Event, len(s.events))
	copy(out, s.events)
	return out
}

func (s *Store) Verify() error {
	if _, err := os.Stat(s.logPath); err != nil {
		return err
	}
	seen := 0
	err := storage.ReadLines(s.logPath, func(line []byte) error {
		var e model.Event
		if err := json.Unmarshal(line, &e); err != nil {
			return fmt.Errorf("%w: line %d: %v", errors.ErrJournalCorrupt, seen, err)
		}
		seen++
		return nil
	})
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if seen != len(s.events) {
		return fmt.Errorf("%w: index length mismatch", errors.ErrJournalCorrupt)
	}
	return nil
}

func (s *Store) ListOffsets() []int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]int64, 0, len(s.events))
	for _, e := range s.events {
		out = append(out, e.Offset)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

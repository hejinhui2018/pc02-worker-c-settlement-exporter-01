package audit

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"time"

	"wogo.local/settlementexporter/internal/storage"
)

type Entry struct {
	BatchID string    `json:"batch_id"`
	Action  string    `json:"action"`
	Detail  string    `json:"detail"`
	At      time.Time `json:"at"`
}

type Store struct {
	root string
	path string
}

func Open(root string) *Store {
	return &Store{
		root: root,
		path: filepath.Join(root, "audit.jsonl"),
	}
}

func (s *Store) Record(batchID, action, detail string) error {
	entry := Entry{
		BatchID: batchID,
		Action:  action,
		Detail:  detail,
		At:      time.Now().UTC(),
	}
	data, err := json.Marshal(entry)
	if err != nil {
		return err
	}
	return storage.AppendLine(s.path, data)
}

func (s *Store) Tail(n int) ([]Entry, error) {
	if n <= 0 {
		n = 10
	}
	var all []Entry
	if err := storage.ReadLines(s.path, func(line []byte) error {
		var e Entry
		if err := json.Unmarshal(line, &e); err != nil {
			return err
		}
		all = append(all, e)
		return nil
	}); err != nil {
		return nil, err
	}
	if len(all) <= n {
		return all, nil
	}
	return append([]Entry(nil), all[len(all)-n:]...), nil
}

func (s *Store) All() ([]Entry, error) {
	var all []Entry
	if err := storage.ReadLines(s.path, func(line []byte) error {
		var e Entry
		if err := json.Unmarshal(line, &e); err != nil {
			return err
		}
		all = append(all, e)
		return nil
	}); err != nil {
		return nil, err
	}
	return all, nil
}

func (e Entry) String() string {
	return fmt.Sprintf("%s %s %s", e.At.Format(time.RFC3339), e.BatchID, e.Action)
}

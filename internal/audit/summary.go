package audit

import "sort"

type Summary struct {
	Total   int            `json:"total"`
	Recent  []Entry        `json:"recent"`
	Counts  map[string]int `json:"counts"`
	ByBatch map[string]int `json:"by_batch"`
}

func (s *Store) Summary(n int) (Summary, error) {
	if n <= 0 {
		n = 10
	}
	entries, err := s.All()
	if err != nil {
		return Summary{}, err
	}
	counts := make(map[string]int, len(entries))
	byBatch := make(map[string]int, len(entries))
	for _, e := range entries {
		counts[e.Action]++
		byBatch[e.BatchID]++
	}
	recent := entries
	if len(recent) > n {
		recent = append([]Entry(nil), recent[len(recent)-n:]...)
	}
	sort.Slice(recent, func(i, j int) bool { return recent[i].At.Before(recent[j].At) })
	return Summary{
		Total:   len(entries),
		Recent:  recent,
		Counts:  counts,
		ByBatch: byBatch,
	}, nil
}

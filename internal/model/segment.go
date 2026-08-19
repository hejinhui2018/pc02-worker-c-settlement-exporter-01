package model

import "time"

type Segment struct {
	BatchID    string    `json:"batch_id"`
	FromOffset int64     `json:"from_offset"`
	ToOffset   int64     `json:"to_offset"`
	Path       string    `json:"path"`
	Rows       int       `json:"rows"`
	TotalCents int64     `json:"total_cents"`
	Checksum   string    `json:"checksum"`
	Durable    bool      `json:"durable"`
	CreatedAt  time.Time `json:"created_at"`
}

func (s Segment) Empty() bool {
	return s.Path == "" && s.Rows == 0 && s.FromOffset == 0 && s.ToOffset == 0
}

package model

import "time"

type Checkpoint struct {
	BatchID   string    `json:"batch_id"`
	NextOffset int64    `json:"next_offset"`
	UpdatedAt time.Time `json:"updated_at"`
}

package model

import "time"

type BatchStatus string

const (
	BatchPending   BatchStatus = "pending"
	BatchRunning   BatchStatus = "running"
	BatchPaused    BatchStatus = "paused"
	BatchFailed    BatchStatus = "failed"
	BatchPublished BatchStatus = "published"
)

type Batch struct {
	ID            string       `json:"id"`
	Name          string       `json:"name"`
	StartOffset   int64        `json:"start_offset"`
	EndOffset     int64        `json:"end_offset"`
	NextOffset    int64        `json:"next_offset"`
	Status        BatchStatus  `json:"status"`
	TotalRows     int          `json:"total_rows"`
	TotalCents    int64        `json:"total_cents"`
	LastError     string       `json:"last_error"`
	ReportPath    string       `json:"report_path"`
	SegmentDir    string       `json:"segment_dir"`
	ManifestPath  string       `json:"manifest_path"`
	CreatedAt     time.Time    `json:"created_at"`
	UpdatedAt     time.Time    `json:"updated_at"`
	PublishedAt   *time.Time   `json:"published_at,omitempty"`
	CompletedAt   *time.Time   `json:"completed_at,omitempty"`
	RecoveredFrom string       `json:"recovered_from,omitempty"`
}

func (b Batch) RangeSize() int64 {
	if b.EndOffset < b.StartOffset {
		return 0
	}
	return b.EndOffset - b.StartOffset + 1
}

func (b Batch) Finished() bool {
	return b.Status == BatchPublished && b.CompletedAt != nil
}

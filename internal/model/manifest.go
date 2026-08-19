package model

import "time"

type Manifest struct {
	BatchID     string    `json:"batch_id"`
	ReportPath   string    `json:"report_path"`
	SegmentPaths []string  `json:"segment_paths"`
	Rows        int       `json:"rows"`
	TotalCents  int64     `json:"total_cents"`
	SHA256      string    `json:"sha256"`
	PublishedAt time.Time `json:"published_at"`
}

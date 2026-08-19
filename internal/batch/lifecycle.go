package batch

import (
	"fmt"
	"time"

	"wogo.local/settlementexporter/internal/errors"
	"wogo.local/settlementexporter/internal/model"
)

func (s *Store) MarkRunning(batchID string) (model.Batch, error) {
	return s.Update(batchID, func(b *model.Batch) error {
		if b.Status != model.BatchPending && b.Status != model.BatchPaused {
			return fmt.Errorf("%w: cannot run from %s", errors.ErrInvalidTransition, b.Status)
		}
		b.Status = model.BatchRunning
		return nil
	})
}

func (s *Store) MarkPaused(batchID string, reason string) (model.Batch, error) {
	return s.Update(batchID, func(b *model.Batch) error {
		b.Status = model.BatchPaused
		b.LastError = reason
		return nil
	})
}

func (s *Store) MarkFailed(batchID string, reason string) (model.Batch, error) {
	return s.Update(batchID, func(b *model.Batch) error {
		b.Status = model.BatchFailed
		b.LastError = reason
		return nil
	})
}

func (s *Store) MarkPublished(batchID, reportPath string, rows int, cents int64) (model.Batch, error) {
	return s.Update(batchID, func(b *model.Batch) error {
		now := time.Now().UTC()
		b.Status = model.BatchPublished
		b.ReportPath = reportPath
		b.TotalRows = rows
		b.TotalCents = cents
		b.CompletedAt = &now
		b.PublishedAt = &now
		b.LastError = ""
		return nil
	})
}

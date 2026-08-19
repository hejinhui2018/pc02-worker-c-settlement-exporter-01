package service

import (
	"context"
	"fmt"
	"sort"

	"wogo.local/settlementexporter/internal/audit"
	"wogo.local/settlementexporter/internal/batch"
	"wogo.local/settlementexporter/internal/checkpoint"
	"wogo.local/settlementexporter/internal/exporter"
	"wogo.local/settlementexporter/internal/journal"
	"wogo.local/settlementexporter/internal/model"
	"wogo.local/settlementexporter/internal/publisher"
	"wogo.local/settlementexporter/internal/recovery"
	"wogo.local/settlementexporter/internal/validate"
	"wogo.local/settlementexporter/internal/verification"
)

type Service struct {
	Root      string
	Audit     *audit.Store
	Journal   *journal.Store
	Batches   *batch.Store
	Checkpts  *checkpoint.Store
	Exporter  exporter.Engine
	Publisher publisher.Publisher
}

func New(root string, a *audit.Store, j *journal.Store, b *batch.Store, c *checkpoint.Store, e exporter.Engine, p publisher.Publisher) *Service {
	return &Service{Root: root, Audit: a, Journal: j, Batches: b, Checkpts: c, Exporter: e, Publisher: p}
}

func (s *Service) record(batchID, action, detail string) {
	if s.Audit == nil {
		return
	}
	_ = s.Audit.Record(batchID, action, detail)
}

func (s *Service) AppendEvent(ctx context.Context, event model.Event) (model.Event, error) {
	if err := ctx.Err(); err != nil {
		return model.Event{}, err
	}
	out, err := s.Journal.Append(event)
	if err != nil {
		s.record(event.BatchID, "append_event_failed", err.Error())
		return model.Event{}, err
	}
	s.record(event.BatchID, "append_event", fmt.Sprintf("offset=%d", out.Offset))
	return out, nil
}

func (s *Service) CreateBatch(ctx context.Context, batch model.Batch) (model.Batch, error) {
	if err := ctx.Err(); err != nil {
		return model.Batch{}, err
	}
	if err := validate.BatchID(batch.ID); err != nil {
		return model.Batch{}, err
	}
	if err := validate.BatchWindow(batch.StartOffset, batch.EndOffset); err != nil {
		return model.Batch{}, err
	}
	out, err := s.Batches.Create(batch)
	if err != nil {
		s.record(batch.ID, "create_batch_failed", err.Error())
		return model.Batch{}, err
	}
	s.record(batch.ID, "create_batch", fmt.Sprintf("range=%d..%d", batch.StartOffset, batch.EndOffset))
	return out, nil
}

func (s *Service) RunBatch(ctx context.Context, batchID string, pageSize int) (model.Batch, error) {
	batchState, err := s.Batches.MarkRunning(batchID)
	if err != nil {
		return model.Batch{}, err
	}
	rec := recovery.Reconciler{Batches: s.Batches, Checkpoints: s.Checkpts}
	state, err := rec.Reconcile(batchID)
	if err != nil {
		_, _ = s.Batches.MarkFailed(batchID, err.Error())
		s.record(batchID, "run_batch_failed", err.Error())
		return model.Batch{}, err
	}
	s.record(batchID, "run_batch_started", fmt.Sprintf("next=%d", state.Checkpoint.NextOffset))
	existingSegments, err := s.Exporter.DurableSegments(batchID)
	if err != nil {
		_, _ = s.Batches.MarkFailed(batchID, err.Error())
		s.record(batchID, "run_batch_failed", err.Error())
		return model.Batch{}, err
	}
	res, err := s.Exporter.Run(ctx, state.Batch, state.Checkpoint, pageSize)
	if err != nil {
		if err := ctx.Err(); err != nil {
			_, _ = s.Batches.MarkPaused(batchID, err.Error())
			s.record(batchID, "run_batch_paused", err.Error())
			return model.Batch{}, err
		}
		_, _ = s.Batches.MarkFailed(batchID, err.Error())
		s.record(batchID, "run_batch_failed", err.Error())
		return model.Batch{}, err
	}
	segments := append(existingSegments, res.Segments...)
	sort.Slice(segments, func(i, j int) bool {
		if segments[i].FromOffset == segments[j].FromOffset {
			return segments[i].ToOffset < segments[j].ToOffset
		}
		return segments[i].FromOffset < segments[j].FromOffset
	})
	manifest, err := s.Publisher.Publish(batchState, segments)
	if err != nil {
		_, _ = s.Batches.MarkFailed(batchID, err.Error())
		s.record(batchID, "publish_failed", err.Error())
		return model.Batch{}, err
	}
	batchState.NextOffset = res.Next
	batchState.TotalRows = manifest.Rows
	batchState.TotalCents = manifest.TotalCents
	if _, err := s.Batches.MarkPublished(batchID, manifest.ReportPath, manifest.Rows, manifest.TotalCents); err != nil {
		return model.Batch{}, err
	}
	s.record(batchID, "batch_published", fmt.Sprintf("rows=%d cents=%d", manifest.Rows, manifest.TotalCents))
	return s.Batches.Load(batchID)
}

func (s *Service) InspectBatch(batchID string) (model.Batch, model.Checkpoint, error) {
	b, err := s.Batches.Load(batchID)
	if err != nil {
		return model.Batch{}, model.Checkpoint{}, err
	}
	cp, err := s.Checkpts.Load(batchID, b.StartOffset)
	if err != nil {
		return model.Batch{}, model.Checkpoint{}, err
	}
	return b, cp, nil
}

func (s *Service) ReportPath(batchID string) (string, error) {
	b, err := s.Batches.Load(batchID)
	if err != nil {
		return "", err
	}
	if b.ReportPath == "" {
		return "", fmt.Errorf("batch %s has no report", batchID)
	}
	return b.ReportPath, nil
}

func (s *Service) VerifyBatch(batchID string) (verification.Summary, error) {
	sum, err := verification.Verify(s.Root, batchID)
	if err != nil {
		s.record(batchID, "verify_failed", err.Error())
		return verification.Summary{}, err
	}
	_ = verification.Save(s.Root, sum)
	if sum.Ok() {
		s.record(batchID, "verify_ok", fmt.Sprintf("rows=%d cents=%d", sum.Rows, sum.TotalCents))
	} else {
		s.record(batchID, "verify_issues", fmt.Sprintf("%d issue(s)", len(sum.Issues)))
	}
	return sum, nil
}

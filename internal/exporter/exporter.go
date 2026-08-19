package exporter

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"time"

	"wogo.local/settlementexporter/internal/checkpoint"
	"wogo.local/settlementexporter/internal/format"
	"wogo.local/settlementexporter/internal/fsutil"
	"wogo.local/settlementexporter/internal/journal"
	"wogo.local/settlementexporter/internal/model"
	"wogo.local/settlementexporter/internal/paths"
	"wogo.local/settlementexporter/internal/storage"
)

type Hooks struct {
	AfterCheckpointSave func(model.Checkpoint)
}

type Engine struct {
	Root       string
	Journal    *journal.Store
	Checkpoints *checkpoint.Store
	Hooks      Hooks
}

type Result struct {
	Segments []model.Segment
	Rows     int
	Cents    int64
	Next     int64
}

func (e Engine) Run(ctx context.Context, batch model.Batch, cp model.Checkpoint, pageSize int) (Result, error) {
	pageSize = model.RunOptions{PageSize: pageSize}.WithDefaults().PageSize
	if err := storage.EnsureDir(paths.SegmentDir(e.Root, batch.ID)); err != nil {
		return Result{}, err
	}
	res := Result{Next: cp.NextOffset}

	// Carry forward durable segments written by a previous (possibly
	// cancelled) run so the publisher receives the complete segment set.
	// Only segments fully below the checkpoint's NextOffset are included;
	// segments at or beyond NextOffset are (re)processed by the loop below.
	existing, err := e.DurableSegments(batch.ID)
	if err != nil {
		return Result{}, err
	}
	for _, seg := range existing {
		if seg.ToOffset < cp.NextOffset {
			res.Segments = append(res.Segments, seg)
		}
	}

	current := cp.NextOffset
	for current <= batch.EndOffset {
		if err := ctx.Err(); err != nil {
			return Result{}, err
		}
		page, err := e.Journal.Page(current, pageSize)
		if err != nil {
			return Result{}, err
		}
		if len(page) == 0 {
			break
		}
		seg, err := e.writeSegment(ctx, batch, page)
		if err != nil {
			return Result{}, err
		}
		if err := e.Checkpoints.Save(model.Checkpoint{BatchID: batch.ID, NextOffset: seg.ToOffset + 1}); err != nil {
			return Result{}, err
		}
		if e.Hooks.AfterCheckpointSave != nil {
			e.Hooks.AfterCheckpointSave(model.Checkpoint{BatchID: batch.ID, NextOffset: seg.ToOffset + 1})
		}
		if err := ctx.Err(); err != nil {
			return Result{}, err
		}
		res.Segments = append(res.Segments, seg)
		res.Rows += seg.Rows
		res.Cents += seg.TotalCents
		current = seg.ToOffset + 1
		res.Next = current
	}
	return res, nil
}

func (e Engine) writeSegment(ctx context.Context, batch model.Batch, events []model.Event) (model.Segment, error) {
	from := events[0].Offset
	to := events[len(events)-1].Offset
	finalPath := filepath.Join(paths.SegmentDir(e.Root, batch.ID), fmt.Sprintf("%06d-%06d.csv", from, to))
	tmp, err := os.CreateTemp(paths.SegmentDir(e.Root, batch.ID), "segment-*.tmp")
	if err != nil {
		return model.Segment{}, err
	}
	defer func() {
		tmp.Close()
		os.Remove(tmp.Name())
	}()
	writer := bufio.NewWriter(tmp)
	rows := make([]model.Row, 0, len(events))
	var total int64
	for _, ev := range events {
		if err := ctx.Err(); err != nil {
			return model.Segment{}, err
		}
		amount := ev.SignedAmount()
		total += amount
		rows = append(rows, model.Row{
			Offset:    ev.Offset,
			AccountID: ev.AccountID,
			Kind:      string(ev.Kind),
			Amount:    format.AmountString(amount),
			Note:      ev.Note,
		})
	}
	data, err := format.EncodeRows(rows)
	if err != nil {
		return model.Segment{}, err
	}
	if _, err := io.Copy(writer, bytes.NewReader(data)); err != nil {
		return model.Segment{}, err
	}
	if err := writer.Flush(); err != nil {
		return model.Segment{}, err
	}
	if err := tmp.Sync(); err != nil {
		return model.Segment{}, err
	}
	if err := tmp.Close(); err != nil {
		return model.Segment{}, err
	}
	if err := os.Rename(tmp.Name(), finalPath); err != nil {
		return model.Segment{}, err
	}
	cp := model.Checkpoint{BatchID: batch.ID, NextOffset: to + 1}
	if err := e.Checkpoints.Save(cp); err != nil {
		return model.Segment{}, err
	}
	if e.Hooks.AfterCheckpointSave != nil {
		e.Hooks.AfterCheckpointSave(cp)
	}
	if err := ctx.Err(); err != nil {
		return model.Segment{}, err
	}
	sum, err := fsutil.SHA256File(finalPath)
	if err != nil {
		return model.Segment{}, err
	}
	seg := model.Segment{
		BatchID:    batch.ID,
		FromOffset: from,
		ToOffset:    to,
		Path:       finalPath,
		Rows:       len(rows),
		TotalCents: total,
		Checksum:   sum,
		Durable:    true,
		CreatedAt:  time.Now().UTC(),
	}
	return seg, nil
}

func (e Engine) DurableSegments(batchID string) ([]model.Segment, error) {
	dir := paths.SegmentDir(e.Root, batchID)
	files, err := filepath.Glob(filepath.Join(dir, "*.csv"))
	if err != nil {
		return nil, err
	}
	out := make([]model.Segment, 0, len(files))
	for _, file := range files {
		base := filepath.Base(file)
		var from, to int64
		if _, err := fmt.Sscanf(base, "%d-%d.csv", &from, &to); err != nil {
			continue
		}
		sum, err := fsutil.SHA256File(file)
		if err != nil {
			return nil, err
		}
		out = append(out, model.Segment{BatchID: batchID, FromOffset: from, ToOffset: to, Path: file, Durable: true, Checksum: sum})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].FromOffset < out[j].FromOffset })
	return out, nil
}

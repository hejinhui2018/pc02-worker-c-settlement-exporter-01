package service_test

import (
	"context"
	"encoding/csv"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"wogo.local/settlementexporter/internal/app"
	"wogo.local/settlementexporter/internal/config"
	"wogo.local/settlementexporter/internal/model"
)

func newTestApp(t *testing.T) (*app.App, string) {
	t.Helper()
	root := t.TempDir()
	a, err := app.New(config.Config{RootDir: root})
	if err != nil {
		t.Fatalf("app.New: %v", err)
	}
	return a, root
}

func TestRunBatchPublishesAllRows(t *testing.T) {
	a, root := newTestApp(t)
	ctx := context.Background()
	for i := 0; i < 3; i++ {
		if _, err := a.Service.AppendEvent(ctx, model.Event{
			BatchID:     "batch-001",
			AccountID:   "acct-a",
			Kind:        model.EventPayment,
			AmountCents: int64(100 * (i + 1)),
			Note:        "normal",
			CreatedAt:   time.Now().UTC(),
		}); err != nil {
			t.Fatalf("append event: %v", err)
		}
	}
	if _, err := a.Service.CreateBatch(ctx, model.Batch{ID: "batch-001", Name: "normal", StartOffset: 0, EndOffset: 2}); err != nil {
		t.Fatalf("create batch: %v", err)
	}
	out, err := a.Service.RunBatch(ctx, "batch-001", 2)
	if err != nil {
		t.Fatalf("run batch: %v", err)
	}
	if out.Status != model.BatchPublished {
		t.Fatalf("status = %s, want published", out.Status)
	}
	report := filepath.Join(root, "batches", "batch-001", "report.csv")
	records := readCSV(t, report)
	if got, want := len(records)-1, 3; got != want {
		t.Fatalf("report rows = %d, want %d", got, want)
	}
	if records[1][3] != "1.00" || records[2][3] != "2.00" || records[3][3] != "3.00" {
		t.Fatalf("unexpected amounts: %#v", records)
	}
}

func TestCancelledRunThenResumeKeepsAllRows(t *testing.T) {
	a, root := newTestApp(t)
	ctx := context.Background()
	for i := 0; i < 3; i++ {
		if _, err := a.Service.AppendEvent(ctx, model.Event{
			BatchID:     "batch-002",
			AccountID:   "acct-b",
			Kind:        model.EventPayment,
			AmountCents: int64(100 * (i + 1)),
			Note:        "cancel",
			CreatedAt:   time.Now().UTC(),
		}); err != nil {
			t.Fatalf("append event: %v", err)
		}
	}
	if _, err := a.Service.CreateBatch(ctx, model.Batch{ID: "batch-002", Name: "cancel", StartOffset: 0, EndOffset: 2}); err != nil {
		t.Fatalf("create batch: %v", err)
	}
	cancelCtx, cancel := context.WithCancel(context.Background())
	a.Service.Exporter.Hooks.AfterCheckpointSave = func(model.Checkpoint) { cancel() }
	_, err := a.Service.RunBatch(cancelCtx, "batch-002", 2)
	if err == nil {
		t.Fatal("run batch should fail after cancellation")
	}
	a.Service.Exporter.Hooks.AfterCheckpointSave = nil
	out, err := a.Service.RunBatch(context.Background(), "batch-002", 2)
	if err != nil {
		t.Fatalf("resume batch: %v", err)
	}
	if out.Status != model.BatchPublished {
		t.Fatalf("status = %s, want published", out.Status)
	}
	report := filepath.Join(root, "batches", "batch-002", "report.csv")
	records := readCSV(t, report)
	if got, want := len(records)-1, 3; got != want {
		t.Fatalf("report rows = %d, want %d", got, want)
	}
	if records[1][3] != "1.00" || records[2][3] != "2.00" || records[3][3] != "3.00" {
		t.Fatalf("unexpected report content: %#v", records)
	}
}

func readCSV(t *testing.T, path string) [][]string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("open report: %v", err)
	}
	defer f.Close()
	r := csv.NewReader(f)
	var out [][]string
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("read csv: %v", err)
		}
		out = append(out, rec)
	}
	return out
}

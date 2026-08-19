package publisher_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"wogo.local/settlementexporter/internal/model"
	"wogo.local/settlementexporter/internal/publisher"
)

func TestPublishRejectsGap(t *testing.T) {
	root := t.TempDir()
	segDir := filepath.Join(root, "batches", "batch-1", "segments")
	if err := os.MkdirAll(segDir, 0o755); err != nil {
		t.Fatal(err)
	}
	seg := filepath.Join(segDir, "000000-000001.csv")
	if err := os.WriteFile(seg, []byte("offset,account_id,kind,amount,note\n0,acct,payment,1.00,a\n1,acct,payment,2.00,b\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	p := publisher.Publisher{Root: root}
	_, err := p.Publish(model.Batch{ID: "batch-1"}, []model.Segment{
		{BatchID: "batch-1", FromOffset: 0, ToOffset: 1, Path: seg, Durable: true, CreatedAt: time.Now().UTC()},
		{BatchID: "batch-1", FromOffset: 3, ToOffset: 4, Path: seg, Durable: true, CreatedAt: time.Now().UTC()},
	})
	if err == nil {
		t.Fatal("publish should reject gap")
	}
}

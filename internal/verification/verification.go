package verification

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"wogo.local/settlementexporter/internal/format"
	"wogo.local/settlementexporter/internal/fsutil"
	"wogo.local/settlementexporter/internal/model"
	"wogo.local/settlementexporter/internal/paths"
	"wogo.local/settlementexporter/internal/storage"
)

type Summary struct {
	BatchID      string    `json:"batch_id"`
	Rows         int       `json:"rows"`
	TotalCents   int64     `json:"total_cents"`
	ReportSHA256 string    `json:"report_sha256"`
	ManifestSHA256 string  `json:"manifest_sha256"`
	VerifiedAt   time.Time `json:"verified_at"`
	Issues       []string  `json:"issues"`
}

func Verify(root, batchID string) (Summary, error) {
	var batch model.Batch
	if err := storage.ReadJSON(paths.BatchFile(root, batchID), &batch); err != nil {
		return Summary{}, err
	}
	manifestPath := paths.ManifestFile(root, batchID)
	var manifest model.Manifest
	if err := storage.ReadJSON(manifestPath, &manifest); err != nil {
		return Summary{}, err
	}
	reportPath := paths.ReportFile(root, batchID)
	report, err := os.Open(reportPath)
	if err != nil {
		return Summary{}, err
	}
	defer report.Close()
	reader := csv.NewReader(report)
	reader.FieldsPerRecord = -1
	summary := Summary{BatchID: batchID, VerifiedAt: time.Now().UTC()}
	headerSeen := false
	var expectedOffset int64 = batch.StartOffset
	for {
		record, err := reader.Read()
		if err != nil {
			if err == io.EOF {
				break
			}
			return Summary{}, err
		}
		if len(record) == 0 {
			continue
		}
		if !headerSeen {
			headerSeen = true
			continue
		}
		if len(record) != 5 {
			summary.Issues = append(summary.Issues, "bad csv shape")
			continue
		}
		offset, err := strconv.ParseInt(record[0], 10, 64)
		if err != nil {
			summary.Issues = append(summary.Issues, err.Error())
			continue
		}
		if offset != expectedOffset {
			summary.Issues = append(summary.Issues, fmt.Sprintf("offset mismatch at %d", offset))
		}
		expectedOffset++
		summary.Rows++
		amt, err := format.DecodeAmountString(record[3])
		if err != nil {
			summary.Issues = append(summary.Issues, err.Error())
			continue
		}
		summary.TotalCents += amt
	}
	summary.ReportSHA256, err = fsutil.SHA256File(reportPath)
	if err != nil {
		return Summary{}, err
	}
	summary.ManifestSHA256, err = fsutil.SHA256File(manifestPath)
	if err != nil {
		return Summary{}, err
	}
	if summary.Rows != manifest.Rows {
		summary.Issues = append(summary.Issues, "row count mismatch")
	}
	if summary.TotalCents != manifest.TotalCents {
		summary.Issues = append(summary.Issues, "amount mismatch")
	}
	if summary.ReportSHA256 == "" {
		summary.Issues = append(summary.Issues, "missing report digest")
	}
	return summary, nil
}

func (s Summary) Ok() bool {
	return len(s.Issues) == 0
}

func (s Summary) Path(root, batchID string) string {
	return filepath.Join(root, "batches", batchID, "verification.json")
}

func Save(root string, summary Summary) error {
	return storage.WriteJSONAtomic(summary.Path(root, summary.BatchID), summary)
}

func Load(root, batchID string) (Summary, error) {
	var sum Summary
	if err := storage.ReadJSON(filepath.Join(root, "batches", batchID, "verification.json"), &sum); err != nil {
		return Summary{}, err
	}
	return sum, nil
}

func (s Summary) Status() string {
	if s.Ok() {
		return "ok"
	}
	return "issues"
}

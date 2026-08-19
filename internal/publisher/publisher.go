package publisher

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"time"

	"wogo.local/settlementexporter/internal/errors"
	"wogo.local/settlementexporter/internal/format"
	"wogo.local/settlementexporter/internal/fsutil"
	"wogo.local/settlementexporter/internal/model"
	"wogo.local/settlementexporter/internal/paths"
	"wogo.local/settlementexporter/internal/storage"
)

type Publisher struct {
	Root string
}

func (p Publisher) Publish(batch model.Batch, segments []model.Segment) (model.Manifest, error) {
	if len(segments) == 0 {
		return model.Manifest{}, fmt.Errorf("%w: no segments", errors.ErrReportMissing)
	}
	sort.Slice(segments, func(i, j int) bool { return segments[i].FromOffset < segments[j].FromOffset })
	if err := validateSegments(segments); err != nil {
		return model.Manifest{}, err
	}
	reportPath := paths.ReportFile(p.Root, batch.ID)
	if err := storage.EnsureDir(filepath.Dir(reportPath)); err != nil {
		return model.Manifest{}, err
	}
	tmp, err := os.CreateTemp(filepath.Dir(reportPath), "report-*.tmp")
	if err != nil {
		return model.Manifest{}, err
	}
	defer func() {
		tmp.Close()
		os.Remove(tmp.Name())
	}()
	writer := csv.NewWriter(tmp)
	var rows int
	var cents int64
	var segmentPaths []string
	headerWritten := false
	for _, seg := range segments {
		segmentPaths = append(segmentPaths, seg.Path)
		f, err := os.Open(seg.Path)
		if err != nil {
			return model.Manifest{}, err
		}
		reader := csv.NewReader(f)
		reader.FieldsPerRecord = -1
		first := true
		localRows := 0
		for {
			record, err := reader.Read()
			if err == io.EOF {
				break
			}
			if err != nil {
				f.Close()
				return model.Manifest{}, err
			}
			if len(record) == 0 {
				continue
			}
			if first {
				first = false
				if !headerWritten {
					if err := writer.Write(record); err != nil {
						f.Close()
						return model.Manifest{}, err
					}
					headerWritten = true
				}
				continue
			}
			if len(record) != 5 {
				f.Close()
				return model.Manifest{}, fmt.Errorf("unexpected csv shape")
			}
			offset, err := strconv.ParseInt(record[0], 10, 64)
			if err != nil {
				f.Close()
				return model.Manifest{}, err
			}
			if err := writer.Write(record); err != nil {
				f.Close()
				return model.Manifest{}, err
			}
			rows++
			if offset != seg.FromOffset+int64(localRows) {
				f.Close()
				return model.Manifest{}, fmt.Errorf("%w: non-contiguous offset", errors.ErrSegmentGap)
			}
			localRows++
			amt, err := format.DecodeAmountString(record[3])
			if err != nil {
				f.Close()
				return model.Manifest{}, err
			}
			cents += amt
		}
		f.Close()
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return model.Manifest{}, err
	}
	if err := tmp.Sync(); err != nil {
		return model.Manifest{}, err
	}
	if err := tmp.Close(); err != nil {
		return model.Manifest{}, err
	}
	if err := os.Rename(tmp.Name(), reportPath); err != nil {
		return model.Manifest{}, err
	}
	sum, err := fsutil.SHA256File(reportPath)
	if err != nil {
		return model.Manifest{}, err
	}
	manifest := model.Manifest{
		BatchID:     batch.ID,
		ReportPath:   reportPath,
		SegmentPaths: segmentPaths,
		Rows:        rows,
		TotalCents:  cents,
		SHA256:      sum,
		PublishedAt: time.Now().UTC(),
	}
	if err := storage.WriteJSONAtomic(paths.ManifestFile(p.Root, batch.ID), manifest); err != nil {
		return model.Manifest{}, err
	}
	return manifest, nil
}

func validateSegments(segments []model.Segment) error {
	for i := range segments {
		if !segments[i].Durable {
			return fmt.Errorf("%w: segment not durable", errors.ErrSegmentGap)
		}
		if segments[i].ToOffset < segments[i].FromOffset {
			return fmt.Errorf("%w: reversed segment", errors.ErrSegmentGap)
		}
		if i > 0 && segments[i-1].ToOffset+1 != segments[i].FromOffset {
			return fmt.Errorf("%w: gap or overlap", errors.ErrSegmentGap)
		}
	}
	return nil
}

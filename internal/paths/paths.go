package paths

import "path/filepath"

func BatchDir(root, batchID string) string {
	return filepath.Join(root, "batches", batchID)
}

func BatchFile(root, batchID string) string {
	return filepath.Join(BatchDir(root, batchID), "batch.json")
}

func CheckpointFile(root, batchID string) string {
	return filepath.Join(BatchDir(root, batchID), "checkpoint.json")
}

func SegmentDir(root, batchID string) string {
	return filepath.Join(BatchDir(root, batchID), "segments")
}

func ReportFile(root, batchID string) string {
	return filepath.Join(BatchDir(root, batchID), "report.csv")
}

func ManifestFile(root, batchID string) string {
	return filepath.Join(BatchDir(root, batchID), "manifest.json")
}

func EventsFile(root string) string {
	return filepath.Join(root, "events.jsonl")
}

func EventsIndexFile(root string) string {
	return filepath.Join(root, "events.index.json")
}

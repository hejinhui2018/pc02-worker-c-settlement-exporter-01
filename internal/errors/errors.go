package errors

import "errors"

var (
	ErrNotFound             = errors.New("not found")
	ErrInvalidTransition    = errors.New("invalid transition")
	ErrCheckpointRegression = errors.New("checkpoint regression")
	ErrJournalCorrupt       = errors.New("journal corrupt")
	ErrSegmentGap           = errors.New("segment gap")
	ErrSegmentOverlap       = errors.New("segment overlap")
	ErrCanceled             = errors.New("canceled")
	ErrReportMissing        = errors.New("report missing")
)

func Is(err, target error) bool {
	return errors.Is(err, target)
}

func Join(primary, secondary error) error {
	if primary == nil {
		return secondary
	}
	if secondary == nil {
		return primary
	}
	return errors.Join(primary, secondary)
}

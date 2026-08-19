package model

import "time"

type RunOptions struct {
	PageSize        int
	MaxSegments     int
	Now             func() time.Time
	CancelAfterSave bool
}

func (o RunOptions) WithDefaults() RunOptions {
	if o.PageSize <= 0 {
		o.PageSize = 64
	}
	if o.MaxSegments <= 0 {
		o.MaxSegments = 1
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	return o
}

package metrics

import "sync/atomic"

type Counters struct {
	RowsWritten   int64
	RowsSkipped   int64
	SegmentsSaved int64
	Recoveries    int64
}

func (c *Counters) AddRowsWritten(n int64) { atomic.AddInt64(&c.RowsWritten, n) }
func (c *Counters) AddRowsSkipped(n int64) { atomic.AddInt64(&c.RowsSkipped, n) }
func (c *Counters) AddSegmentsSaved(n int64) { atomic.AddInt64(&c.SegmentsSaved, n) }
func (c *Counters) AddRecoveries(n int64) { atomic.AddInt64(&c.Recoveries, n) }

func (c *Counters) Snapshot() Counters {
	return Counters{
		RowsWritten:   atomic.LoadInt64(&c.RowsWritten),
		RowsSkipped:   atomic.LoadInt64(&c.RowsSkipped),
		SegmentsSaved: atomic.LoadInt64(&c.SegmentsSaved),
		Recoveries:    atomic.LoadInt64(&c.Recoveries),
	}
}

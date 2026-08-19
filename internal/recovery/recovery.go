package recovery

import (
	"fmt"

	"wogo.local/settlementexporter/internal/batch"
	"wogo.local/settlementexporter/internal/checkpoint"
	"wogo.local/settlementexporter/internal/model"
)

type State struct {
	Batch      model.Batch
	Checkpoint model.Checkpoint
}

type Reconciler struct {
	Batches    *batch.Store
	Checkpoints *checkpoint.Store
}

func (r Reconciler) Reconcile(batchID string) (State, error) {
	b, err := r.Batches.Load(batchID)
	if err != nil {
		return State{}, err
	}
	cp, err := r.Checkpoints.Load(batchID, b.StartOffset)
	if err != nil {
		return State{}, err
	}
	if cp.BatchID == "" {
		cp.BatchID = batchID
	}
	if cp.NextOffset == 0 {
		cp.NextOffset = b.StartOffset
	}
	if cp.NextOffset < b.StartOffset {
		return State{}, fmt.Errorf("checkpoint below batch start")
	}
	return State{Batch: b, Checkpoint: cp}, nil
}

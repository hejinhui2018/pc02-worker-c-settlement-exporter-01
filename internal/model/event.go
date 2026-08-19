package model

import "time"

type EventKind string

const (
	EventPayment EventKind = "payment"
	EventRefund  EventKind = "refund"
)

type Event struct {
	Offset     int64     `json:"offset"`
	BatchID    string    `json:"batch_id"`
	AccountID  string    `json:"account_id"`
	Kind       EventKind `json:"kind"`
	AmountCents int64    `json:"amount_cents"`
	Note       string    `json:"note"`
	CreatedAt  time.Time `json:"created_at"`
}

func (e Event) SignedAmount() int64 {
	if e.Kind == EventRefund {
		return -e.AmountCents
	}
	return e.AmountCents
}

func (e Event) IsZero() bool {
	return e.BatchID == "" && e.AccountID == "" && e.AmountCents == 0 && e.CreatedAt.IsZero()
}

package validate

import (
	"fmt"
	"strings"
	"time"

	"wogo.local/settlementexporter/internal/model"
)

func Event(e model.Event) error {
	if strings.TrimSpace(e.BatchID) == "" {
		return fmt.Errorf("batch_id is required")
	}
	if strings.TrimSpace(e.AccountID) == "" {
		return fmt.Errorf("account_id is required")
	}
	if e.AmountCents <= 0 {
		return fmt.Errorf("amount_cents must be positive")
	}
	switch e.Kind {
	case model.EventPayment, model.EventRefund:
	default:
		return fmt.Errorf("kind %q is invalid", e.Kind)
	}
	if e.CreatedAt.IsZero() {
		return fmt.Errorf("created_at is required")
	}
	return nil
}

func BatchID(id string) error {
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("batch id is required")
	}
	return nil
}

func BatchWindow(start, end int64) error {
	if start < 0 || end < start {
		return fmt.Errorf("invalid batch window")
	}
	return nil
}

func Time(t time.Time) error {
	if t.IsZero() {
		return fmt.Errorf("time is zero")
	}
	return nil
}

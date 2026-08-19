package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"wogo.local/settlementexporter/internal/app"
	"wogo.local/settlementexporter/internal/config"
	"wogo.local/settlementexporter/internal/model"
)

func Execute(args []string) error {
	cfg := config.Config{}.WithDefaults()
	if len(args) < 2 {
		return runServe(cfg)
	}
	switch args[1] {
	case "serve":
		return runServe(cfg)
	case "seed":
		return runSeed(cfg)
	case "run":
		if len(args) < 3 {
			return fmt.Errorf("missing batch id")
		}
		return runBatch(cfg, args[2])
	case "inspect":
		if len(args) < 3 {
			return fmt.Errorf("missing batch id")
		}
		return runInspect(cfg, args[2])
	case "verify":
		if len(args) < 3 {
			return fmt.Errorf("missing batch id")
		}
		return runVerify(cfg, args[2])
	default:
		return fmt.Errorf("unknown command %q", args[1])
	}
}

func runServe(cfg config.Config) error {
	a, err := app.New(cfg)
	if err != nil {
		return err
	}
	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           a.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	fmt.Fprintln(os.Stderr, "listening on", cfg.Addr)
	return srv.ListenAndServe()
}

func runSeed(cfg config.Config) error {
	a, err := app.New(cfg)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	for i := 0; i < 5; i++ {
		_, err := a.Service.AppendEvent(ctx, model.Event{
			BatchID:    "batch-001",
			AccountID:  fmt.Sprintf("acct-%02d", i),
			Kind:       model.EventPayment,
			AmountCents: int64(1000 + i*100),
			Note:       "seed",
			CreatedAt:  time.Now().UTC(),
		})
		if err != nil {
			return err
		}
	}
	_, err = a.Service.CreateBatch(ctx, model.Batch{ID: "batch-001", Name: "seeded", StartOffset: 0, EndOffset: 4})
	return err
}

func runBatch(cfg config.Config, batchID string) error {
	a, err := app.New(cfg)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, err = a.Service.RunBatch(ctx, batchID, cfg.PageSize)
	return err
}

func runInspect(cfg config.Config, batchID string) error {
	a, err := app.New(cfg)
	if err != nil {
		return err
	}
	b, cp, err := a.Service.InspectBatch(batchID)
	if err != nil {
		return err
	}
	auditSummary, err := a.Service.Audit.Summary(8)
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(map[string]any{"batch": b, "checkpoint": cp, "audit": auditSummary})
}

func runVerify(cfg config.Config, batchID string) error {
	a, err := app.New(cfg)
	if err != nil {
		return err
	}
	sum, err := a.Service.VerifyBatch(batchID)
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(sum)
}

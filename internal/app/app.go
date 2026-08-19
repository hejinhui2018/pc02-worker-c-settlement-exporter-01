package app

import (
	"net/http"

	"wogo.local/settlementexporter/internal/audit"
	"wogo.local/settlementexporter/internal/batch"
	"wogo.local/settlementexporter/internal/checkpoint"
	"wogo.local/settlementexporter/internal/config"
	"wogo.local/settlementexporter/internal/exporter"
	"wogo.local/settlementexporter/internal/httpapi"
	"wogo.local/settlementexporter/internal/journal"
	"wogo.local/settlementexporter/internal/publisher"
	"wogo.local/settlementexporter/internal/service"
)

type App struct {
	Config config.Config
	Service *service.Service
	Server  *httpapi.Server
}

func New(cfg config.Config) (*App, error) {
	cfg = cfg.WithDefaults()
	j, err := journal.Open(cfg.RootDir)
	if err != nil {
		return nil, err
	}
	auditStore := audit.Open(cfg.RootDir)
	b, err := batch.Open(cfg.RootDir)
	if err != nil {
		return nil, err
	}
	c := checkpoint.Open(cfg.RootDir)
	e := exporter.Engine{Root: cfg.RootDir, Journal: j, Checkpoints: c}
	p := publisher.Publisher{Root: cfg.RootDir}
	svc := service.New(cfg.RootDir, auditStore, j, b, c, e, p)
	return &App{
		Config: cfg,
		Service: svc,
		Server: httpapi.New(svc),
	}, nil
}

func (a *App) Handler() http.Handler { return a.Server.Handler() }

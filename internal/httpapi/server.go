package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"wogo.local/settlementexporter/internal/model"
	"wogo.local/settlementexporter/internal/service"
)

type Server struct {
	svc *service.Service
	mux *http.ServeMux
}

func New(svc *service.Service) *Server {
	s := &Server{svc: svc, mux: http.NewServeMux()}
	s.routes()
	return s
}

func (s *Server) Handler() http.Handler { return s.mux }

func (s *Server) routes() {
	s.mux.HandleFunc("POST /v1/events", s.appendEvent)
	s.mux.HandleFunc("POST /v1/batches", s.createBatch)
	s.mux.HandleFunc("POST /v1/batches/", s.batchAction)
	s.mux.HandleFunc("GET /v1/batches/", s.batchAction)
}

func (s *Server) withTimeout(r *http.Request) (context.Context, context.CancelFunc) {
	timeout := 10 * time.Second
	if d, ok := r.Context().Deadline(); ok {
		return context.WithDeadline(r.Context(), d)
	}
	return context.WithTimeout(r.Context(), timeout)
}

func (s *Server) appendEvent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var evt model.Event
	if err := json.NewDecoder(r.Body).Decode(&evt); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	ctx, cancel := s.withTimeout(r)
	defer cancel()
	out, err := s.svc.AppendEvent(ctx, evt)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusCreated, out)
}

func (s *Server) createBatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req model.Batch
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	ctx, cancel := s.withTimeout(r)
	defer cancel()
	out, err := s.svc.CreateBatch(ctx, req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusCreated, out)
}

func (s *Server) batchAction(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/v1/batches/")
	if path == r.URL.Path {
		http.NotFound(w, r)
		return
	}
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		http.NotFound(w, r)
		return
	}
	batchID := parts[0]
	switch {
	case len(parts) == 1 && r.Method == http.MethodGet:
		b, cp, err := s.svc.InspectBatch(batchID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"batch": b, "checkpoint": cp})
	case len(parts) == 2 && parts[1] == "run" && r.Method == http.MethodPost:
		ctx, cancel := s.withTimeout(r)
		defer cancel()
		b, err := s.svc.RunBatch(ctx, batchID, 64)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, http.StatusOK, b)
	case len(parts) == 2 && parts[1] == "report" && r.Method == http.MethodGet:
		path, err := s.svc.ReportPath(batchID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		http.ServeFile(w, r, path)
	case len(parts) == 2 && parts[1] == "verify" && r.Method == http.MethodGet:
		sum, err := s.svc.VerifyBatch(batchID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, http.StatusOK, sum)
	default:
		http.NotFound(w, r)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"developer-metrics-pipeline/aggregator/internal/domain"
	"developer-metrics-pipeline/aggregator/internal/infra/repository"
)

type QueueHealth interface {
	Health(ctx context.Context) error
}

type MetricsRepository interface {
	ListEventsByDeveloper(ctx context.Context, developerID string) ([]domain.ProcessedEvent, error)
	GetSummary(ctx context.Context, developerID string) (domain.Summary, error)
	Health(ctx context.Context) error
}

type Server struct {
	repository  MetricsRepository
	queueHealth QueueHealth
}

func NewServer(repository MetricsRepository, queueHealth QueueHealth) Server {
	return Server{repository: repository, queueHealth: queueHealth}
}

func (s Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", s.handleHealth)
	mux.HandleFunc("GET /metrics/", s.handleMetrics)
	return mux
}

func (s Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	// /health/ valida saúde da fila e do banco de dados, retornando 503 se algum estiver com problema
	if err := s.queueHealth.Health(ctx); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"status": "unhealthy", "sqs": err.Error()})
		return
	}
	if err := s.repository.Health(ctx); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"status": "unhealthy", "dynamodb": err.Error()})
		return
	}

	// se ambos estiverem saudáveis, retorna 200
	writeJSON(w, http.StatusOK, map[string]any{"status": "healthy"})
}

func (s Server) handleMetrics(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/metrics/")
	// /metrics/{developer_id} retorna os eventos processados do desenvolvedor

	if path == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"erro": "developer_id é obrigatório"})
		return
	}
	// /metrics/{developer_id}/summary retorna o resumo do desenvolvedor
	if strings.HasSuffix(path, "/summary") {
		developerID := strings.TrimSuffix(path, "/summary")
		developerID = strings.TrimSuffix(developerID, "/")
		summary, err := s.repository.GetSummary(r.Context(), developerID)
		if errors.Is(err, repository.ErrNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"erro": "summary não encontrado"})
			return
		}
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"erro": err.Error()})
			return
		}
		// se encontrado, retorna o resumo do desenvolvedor
		writeJSON(w, http.StatusOK, summary)
		return
	}

	developerID := strings.TrimSuffix(path, "/")
	events, err := s.repository.ListEventsByDeveloper(r.Context(), developerID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"erro": err.Error()})
		return
	}
	// se encontrado, retorna os eventos processados do desenvolvedor
	writeJSON(w, http.StatusOK, events)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

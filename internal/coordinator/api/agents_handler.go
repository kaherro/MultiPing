package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/kaherro/MultiPing/internal/auth"
	"github.com/kaherro/MultiPing/internal/domain"
)

type AgentStore interface {
	Create(context.Context, *domain.Agent) error
	List(context.Context) ([]domain.Agent, error)
	Delete(context.Context, int64) error
}

type AgentsHandler struct {
	store  AgentStore
	logger *slog.Logger
}

func NewAgentsHandler(store AgentStore, logger *slog.Logger) *AgentsHandler {
	return &AgentsHandler{store: store, logger: logger}
}

func (h *AgentsHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/agents", h.create)
	mux.HandleFunc("GET /api/agents", h.list)
	mux.HandleFunc("DELETE /api/agents/{id}", h.delete)
}

func (h *AgentsHandler) create(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name string `json:"name"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10))
	dec.DisallowUnknownFields()
	if dec.Decode(&input) != nil || dec.Decode(new(any)) != io.EOF {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	name := strings.TrimSpace(input.Name)
	if name == "" || strings.ContainsRune(name, 0) {
		writeError(w, http.StatusBadRequest, "invalid agent name")
		return
	}
	token, err := auth.GenerateToken()
	if err != nil {
		h.logger.Error("generate agent token", "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	a := domain.Agent{Name: name, TokenHash: auth.HashToken(token), Enabled: true}
	if err := h.store.Create(r.Context(), &a); err != nil {
		if errors.Is(err, domain.ErrAlreadyExists) {
			writeError(w, http.StatusConflict, "agent name already exists")
			return
		}
		h.logger.Error("create agent", "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusCreated, struct {
		domain.Agent
		Token string `json:"token"`
	}{Agent: a, Token: token})
}

func (h *AgentsHandler) list(w http.ResponseWriter, r *http.Request) {
	agents, err := h.store.List(r.Context())
	if err != nil {
		h.logger.Error("list agents", "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, agents)
}

func (h *AgentsHandler) delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	err = h.store.Delete(r.Context(), id)
	switch {
	case err == nil:
		w.WriteHeader(http.StatusNoContent)
	case errors.Is(err, domain.ErrNotFound):
		writeError(w, http.StatusNotFound, "agent not found")
	case errors.Is(err, domain.ErrAgentInUse):
		writeError(w, http.StatusConflict, "agent has linked jobs")
	default:
		h.logger.Error("delete agent", "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
	}
}

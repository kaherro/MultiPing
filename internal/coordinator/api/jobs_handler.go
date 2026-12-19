package api

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/kaherro/MultiPing/internal/domain"
)

type JobClaimer interface {
	ClaimPending(context.Context, int64) ([]domain.Job, error)
}

func ClaimJobs(store JobClaimer, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := AgentIDFromContext(r.Context())
		if !ok {
			unauthorizedAgent(w)
			return
		}
		jobs, err := store.ClaimPending(r.Context(), id)
		if err != nil {
			logger.Error("claim jobs", "agent_id", id, "err", err)
			writeError(w, http.StatusInternalServerError, "internal error")
			return
		}
		if jobs == nil {
			jobs = []domain.Job{}
		}
		writeJSON(w, http.StatusOK, jobs)
	}
}

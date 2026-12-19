package api

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/kaherro/MultiPing/internal/domain"
)

type HeartbeatStore interface {
	Touch(context.Context, int64) error
}

func Heartbeat(store HeartbeatStore, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := AgentIDFromContext(r.Context())
		if !ok {
			unauthorizedAgent(w)
			return
		}
		err := store.Touch(r.Context(), id)
		if errors.Is(err, domain.ErrNotFound) {
			unauthorizedAgent(w)
			return
		}
		if err != nil {
			logger.Error("agent heartbeat", "err", err)
			writeError(w, http.StatusInternalServerError, "internal error")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

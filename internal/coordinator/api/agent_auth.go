package api

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/kaherro/MultiPing/internal/auth"
	"github.com/kaherro/MultiPing/internal/domain"
)

type AgentLookup interface {
	GetByTokenHash(context.Context, string) (*domain.Agent, error)
}

type agentIDKey struct{}

func AgentIDFromContext(ctx context.Context) (int64, bool) {
	id, ok := ctx.Value(agentIDKey{}).(int64)
	return id, ok
}

func AgentAuth(store AgentLookup, logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		headers := r.Header.Values("Authorization")
		fields := strings.Fields(r.Header.Get("Authorization"))
		if len(headers) != 1 || len(fields) != 2 || !strings.EqualFold(fields[0], "Bearer") {
			unauthorizedAgent(w)
			return
		}
		agent, err := store.GetByTokenHash(r.Context(), auth.HashToken(fields[1]))
		switch {
		case errors.Is(err, domain.ErrNotFound):
			unauthorizedAgent(w)
		case err != nil:
			logger.Error("lookup agent", "err", err)
			writeError(w, http.StatusInternalServerError, "internal error")
		case !agent.Enabled:
			writeError(w, http.StatusForbidden, "agent disabled")
		default:
			ctx := context.WithValue(r.Context(), agentIDKey{}, agent.ID)
			next.ServeHTTP(w, r.WithContext(ctx))
		}
	})
}

func unauthorizedAgent(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", "Bearer")
	writeError(w, http.StatusUnauthorized, "invalid or missing agent token")
}

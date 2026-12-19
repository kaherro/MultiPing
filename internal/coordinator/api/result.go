package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/kaherro/MultiPing/internal/domain"
)

type JobCompleter interface {
	Complete(context.Context, int64, int64, domain.JobResult) error
}

func SubmitResult(store JobCompleter, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		agentID, ok := AgentIDFromContext(r.Context())
		if !ok {
			unauthorizedAgent(w)
			return
		}
		jobID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil || jobID <= 0 {
			writeError(w, 400, "invalid job id")
			return
		}
		var result domain.JobResult
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
		dec.DisallowUnknownFields()
		if dec.Decode(&result) != nil || dec.Decode(new(any)) != io.EOF || !validResult(result) {
			writeError(w, 400, "invalid check result")
			return
		}
		err = store.Complete(r.Context(), agentID, jobID, result)
		switch {
		case err == nil:
			w.WriteHeader(http.StatusNoContent)
		case errors.Is(err, domain.ErrNotFound):
			writeError(w, 404, "job not found")
		case errors.Is(err, domain.ErrJobConflict):
			writeError(w, 409, "job cannot accept this result")
		default:
			logger.Error("complete job", "job_id", jobID, "err", err)
			writeError(w, 500, "internal error")
		}
	}
}

func validResult(v domain.JobResult) bool {
	if v.OK == nil || v.LatencyMS == nil || *v.LatencyMS < 0 || *v.LatencyMS > math.MaxInt32 || v.CheckedAt.IsZero() || strings.ContainsRune(v.Error, 0) {
		return false
	}
	if v.HTTPCode == 0 {
		return !*v.OK && strings.TrimSpace(v.Error) != ""
	}
	return v.HTTPCode >= 100 && v.HTTPCode <= 599 && *v.OK == (v.HTTPCode >= 200 && v.HTTPCode < 400 && v.Error == "")
}

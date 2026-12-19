package api

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/kaherro/MultiPing/internal/domain"
)

type ResultStore interface {
	History(context.Context, domain.ResultFilter) ([]domain.ResultRecord, error)
}

type ResultsHandler struct {
	store  ResultStore
	logger *slog.Logger
}

func NewResultsHandler(store ResultStore, logger *slog.Logger) *ResultsHandler {
	return &ResultsHandler{store: store, logger: logger}
}

func (h *ResultsHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/results", h.list)
	mux.HandleFunc("GET /api/sites/{site_id}/results", h.list)
	mux.HandleFunc("GET /api/agents/{agent_id}/results", h.list)
}

func (h *ResultsHandler) list(w http.ResponseWriter, r *http.Request) {
	filter, err := resultFilter(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	limit := filter.Limit
	filter.Limit++
	rows, err := h.store.History(r.Context(), filter)
	if err != nil {
		h.logger.Error("list check results", "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if rows == nil {
		rows = []domain.ResultRecord{}
	}
	var next *string
	if len(rows) > limit {
		rows = rows[:limit]
		last := rows[limit-1]
		cursor := fmt.Sprintf("%s,%d", last.CheckedAt.UTC().Format(time.RFC3339Nano), last.ID)
		next = &cursor
	}
	writeJSON(w, http.StatusOK, struct {
		Items []domain.ResultRecord `json:"items"`
		Next  *string               `json:"next_cursor"`
	}{rows, next})
}

func resultFilter(r *http.Request) (domain.ResultFilter, error) {
	f := domain.ResultFilter{Limit: 50}
	q, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		return f, errors.New("invalid query")
	}
	for _, key := range []string{"site_id", "agent_id"} {
		if path := r.PathValue(key); path != "" {
			if q.Has(key) && q.Get(key) != path {
				return f, fmt.Errorf("conflicting %s", key)
			}
			if !q.Has(key) {
				q.Set(key, path)
			}
		}
	}
	for k, values := range q {
		if len(values) != 1 {
			return f, fmt.Errorf("duplicate %s", k)
		}
		v := values[0]
		switch k {
		case "site_id", "agent_id":
			id, err := strconv.ParseInt(v, 10, 64)
			if err != nil || id <= 0 {
				return f, fmt.Errorf("invalid %s", k)
			}
			if k == "site_id" {
				f.SiteID = &id
			} else {
				f.AgentID = &id
			}
		case "from", "to":
			ts, err := time.Parse(time.RFC3339Nano, v)
			if err != nil {
				return f, fmt.Errorf("%s must be RFC3339", k)
			}
			if k == "from" {
				f.From = &ts
			} else {
				f.To = &ts
			}
		case "ok":
			if v != "true" && v != "false" {
				return f, errors.New("ok must be true or false")
			}
			ok := v == "true"
			f.OK = &ok
		case "limit":
			n, err := strconv.Atoi(v)
			if err != nil || n < 1 || n > 100 {
				return f, errors.New("limit must be between 1 and 100")
			}
			f.Limit = n
		case "cursor":
			stamp, rawID, _ := strings.Cut(v, ",")
			ts, timeErr := time.Parse(time.RFC3339Nano, stamp)
			id, idErr := strconv.ParseInt(rawID, 10, 64)
			if timeErr != nil || idErr != nil || id <= 0 {
				return f, errors.New("invalid cursor")
			}
			f.BeforeTime = &ts
			f.BeforeID = id
		default:
			return f, errors.New("unknown query parameter")
		}
	}
	if f.From != nil && f.To != nil && !f.From.Before(*f.To) {
		return f, errors.New("from must precede to")
	}
	return f, nil
}

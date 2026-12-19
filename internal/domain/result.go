package domain

import (
	"errors"
	"time"
)

var ErrJobConflict = errors.New("job cannot accept this result")

type JobResult struct {
	OK        *bool     `json:"ok"`
	HTTPCode  int       `json:"http_code"`
	LatencyMS *int      `json:"latency_ms"`
	Error     string    `json:"error,omitempty"`
	CheckedAt time.Time `json:"checked_at"`
}

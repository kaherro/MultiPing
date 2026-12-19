package domain

import (
	"errors"
	"time"
)

var ErrAgentInUse = errors.New("agent has linked jobs")

type Agent struct {
	ID         int64      `json:"id"`
	Name       string     `json:"name"`
	TokenHash  string     `json:"-"`
	Enabled    bool       `json:"enabled"`
	LastSeenAt *time.Time `json:"last_seen_at"`
	CreatedAt  *time.Time `json:"created_at"`
}

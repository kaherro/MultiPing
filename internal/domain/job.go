package domain

import "time"

type JobStatus string

const (
    JobStatusPending   JobStatus = "pending"
    JobStatusAssigned  JobStatus = "assigned"
    JobStatusCompleted JobStatus = "completed"
    JobStatusFailed    JobStatus = "failed"
)

type Job struct {
	ID         int64      `json:"id"`
	SiteID     int64      `json:"site_id"`
	AgentID    int64      `json:"-"`
	Status     JobStatus  `json:"-"`
	CreatedAt  time.Time  `json:"-"`
	AssignedAt *time.Time `json:"-"`
	DeadlineAt *time.Time `json:"deadline_at"`
	FinishedAt *time.Time `json:"-"`

	URL       string `json:"url"`
	TimeoutMS int    `json:"timeout_ms"`
}

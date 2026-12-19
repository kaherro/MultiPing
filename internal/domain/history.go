package domain

import "time"

type ResultRecord struct {
	ID        int64     `json:"id"`
	JobID     *int64    `json:"job_id"`
	SiteID    int64     `json:"site_id"`
	AgentID   *int64    `json:"agent_id"`
	OK        bool      `json:"ok"`
	HTTPCode  *int      `json:"http_code"`
	LatencyMS *int      `json:"latency_ms"`
	Error     *string   `json:"error"`
	CheckedAt time.Time `json:"checked_at"`
}

type ResultFilter struct {
	SiteID, AgentID *int64
	OK              *bool
	From, To        *time.Time
	BeforeTime      *time.Time
	BeforeID        int64
	Limit           int
}

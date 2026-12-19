-- +goose Up
ALTER TABLE sites ADD COLUMN next_check_at TIMESTAMPTZ NOT NULL DEFAULT NOW();

CREATE INDEX idx_sites_due ON sites (next_check_at, id) WHERE enabled;
CREATE INDEX idx_jobs_active_pair ON jobs (site_id, agent_id)
    WHERE status IN ('pending', 'assigned');
CREATE INDEX idx_jobs_deadline ON jobs (deadline_at) WHERE status = 'assigned';

-- +goose Down
DROP INDEX idx_jobs_deadline;
DROP INDEX idx_jobs_active_pair;
DROP INDEX idx_sites_due;
ALTER TABLE sites DROP COLUMN next_check_at;

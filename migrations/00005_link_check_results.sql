-- SQLBook: Code
-- +goose Up
ALTER TABLE check_results
    ADD COLUMN job_id BIGINT UNIQUE REFERENCES jobs(id) ON DELETE SET NULL,
    ADD COLUMN agent_id BIGINT REFERENCES agents(id);

CREATE INDEX idx_check_results_agent_checked_at
    ON check_results (agent_id, checked_at DESC);

-- +goose Down
ALTER TABLE check_results DROP COLUMN job_id, DROP COLUMN agent_id;

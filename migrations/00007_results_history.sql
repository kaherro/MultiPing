-- +goose Up
CREATE INDEX idx_check_results_history ON check_results (checked_at DESC, id DESC);

-- +goose Down
DROP INDEX idx_check_results_history;

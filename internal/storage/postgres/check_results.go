package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kaherro/MultiPing/internal/domain"
)

type CheckResultRepo struct {
	pool *pgxpool.Pool
}

func NewCheckResultRepo(pool *pgxpool.Pool) *CheckResultRepo {
	return &CheckResultRepo{pool: pool}
}

func (r *CheckResultRepo) Create(ctx context.Context, c *domain.CheckResult) error {
	var errText any
	if c.Error != nil {
		errText = c.Error.Error()
	}

	_, err := r.pool.Exec(ctx, `
		INSERT INTO check_results (
			site_id, ok, http_code, latency_ms, error, checked_at
		)
		VALUES ($1, $2, $3, $4, $5, $6)`,
		c.SiteID, c.OK, c.HTTPCode, c.LatencyMS, errText, c.CheckedAT,
	)

	return err
}

func (r *CheckResultRepo) History(ctx context.Context, f domain.ResultFilter) ([]domain.ResultRecord, error) {
	rows, err := r.pool.Query(ctx, `
 SELECT id,job_id,site_id,agent_id,ok,http_code,latency_ms,error,checked_at
 FROM check_results
 WHERE (@site::bigint IS NULL OR site_id=@site)
 AND (@agent::bigint IS NULL OR agent_id=@agent)
 AND (@ok::boolean IS NULL OR ok=@ok)
 AND (@start::timestamptz IS NULL OR checked_at>=@start)
 AND (@end_time::timestamptz IS NULL OR checked_at<@end_time)
 AND (@before::timestamptz IS NULL OR (checked_at,id)<(@before,@before_id))
 ORDER BY checked_at DESC,id DESC LIMIT @limit`, pgx.NamedArgs{
		"site": f.SiteID, "agent": f.AgentID, "ok": f.OK, "start": f.From, "end_time": f.To,
		"before": f.BeforeTime, "before_id": f.BeforeID, "limit": f.Limit,
	})
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[domain.ResultRecord])
}

func (r *CheckResultRepo) Delete(ctx context.Context, id int64) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM check_results WHERE id = $1`, id)
	if err != nil {
		return err
	}

	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

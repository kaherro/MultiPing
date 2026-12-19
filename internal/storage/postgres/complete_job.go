package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/kaherro/MultiPing/internal/domain"
)

func (r *JobsRepo) Complete(ctx context.Context, agentID, jobID int64, result domain.JobResult) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var status domain.JobStatus
		var siteID int64
		err := tx.QueryRow(ctx, `SELECT status,site_id FROM jobs
	WHERE id=$1 AND agent_id=$2 FOR UPDATE`, jobID, agentID).Scan(&status, &siteID)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrNotFound
		}
		if err != nil {
			return err
		}

		switch status {
		case domain.JobStatusCompleted:
			var same bool
			err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM check_results
	WHERE job_id=$1 AND ok=$2 AND http_code=$3 AND latency_ms=$4
	AND error IS NOT DISTINCT FROM NULLIF($5::text,'') AND checked_at=$6)`,
				jobID, result.OK, result.HTTPCode, result.LatencyMS, result.Error, result.CheckedAt).Scan(&same)
			if err != nil {
				return err
			}
			if !same {
				return domain.ErrJobConflict
			}
			return nil
		case domain.JobStatusAssigned:
			_, err = tx.Exec(ctx, `INSERT INTO check_results
	(job_id,agent_id,site_id,ok,http_code,latency_ms,error,checked_at)
	VALUES ($1,$2,$3,$4,$5,$6,NULLIF($7::text,''),$8)`,
				jobID, agentID, siteID, result.OK, result.HTTPCode, result.LatencyMS, result.Error, result.CheckedAt)
			if err != nil {
				return err
			}
			_, err = tx.Exec(ctx, `UPDATE jobs SET status='completed',finished_at=NOW() WHERE id=$1`, jobID)
			return err
		default:
			return domain.ErrJobConflict
		}
	})
}

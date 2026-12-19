package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

func (r *JobsRepo) ScheduleDue(ctx context.Context, offlineTimeout time.Duration) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
 UPDATE jobs SET status='failed',finished_at=NOW()
 WHERE (status='assigned' AND deadline_at <= NOW())
    OR (status='pending' AND created_at <= NOW() - INTERVAL '90 seconds')`)
		if err != nil {
			return err
		}

		_, err = tx.Exec(ctx, `
 WITH online AS (
     SELECT id FROM agents
     WHERE enabled AND last_seen_at >= NOW() - $1::bigint * INTERVAL '1 millisecond'
 ), due AS (
     SELECT id FROM sites
     WHERE enabled AND next_check_at <= NOW() AND EXISTS (SELECT 1 FROM online)
     ORDER BY next_check_at, id
     FOR UPDATE SKIP LOCKED
 ), scheduled AS (
     UPDATE sites s
     SET next_check_at = NOW() + s.interval_sec * INTERVAL '1 second'
     FROM due WHERE s.id = due.id
     RETURNING s.id
 )
 INSERT INTO jobs (site_id, agent_id)
 SELECT s.id, a.id FROM scheduled s CROSS JOIN online a
 WHERE NOT EXISTS (
     SELECT 1 FROM jobs j WHERE j.site_id=s.id AND j.agent_id=a.id
       AND j.status IN ('pending','assigned')
 )`, offlineTimeout.Milliseconds())
		return err
	})
}

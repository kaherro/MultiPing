package runner

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/kaherro/MultiPing/internal/checker"
	"github.com/kaherro/MultiPing/internal/domain"
)

type Coordinator interface {
	ClaimJobs(context.Context) ([]domain.Job, error)
	SubmitResult(context.Context, int64, domain.CheckResult) error
}

func Poll(ctx context.Context, client Coordinator, chk checker.Checker, workers int, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for ctx.Err() == nil {
		jobs, err := client.ClaimJobs(ctx)
		if err == nil {
			RunPool(ctx, client, chk, workers, jobs)
		} else if ctx.Err() == nil {
			slog.Error("claim jobs", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func RunPool(ctx context.Context, client Coordinator, chk checker.Checker, workers int, batch []domain.Job) {
	if len(batch) == 0 {
		return
	}
	jobs := make(chan domain.Job, len(batch))
	for _, job := range batch {
		jobs <- job
	}
	close(jobs)
	var wg sync.WaitGroup
	for range min(workers, len(batch)) {
		wg.Go(func() {
			for job := range jobs {
				if ctx.Err() != nil {
					return
				}
				if job.DeadlineAt != nil && !time.Now().Before(*job.DeadlineAt) {
					slog.Warn("skipping expired job", "job_id", job.ID)
					continue
				}
				site := domain.Site{ID: job.SiteID, URL: job.URL, TimeoutMS: job.TimeoutMS}
				result := chk.Check(ctx, site)
				if ctx.Err() != nil {
					return
				}
				submitCtx := ctx
				var cancel context.CancelFunc
				if job.DeadlineAt != nil {
					submitCtx, cancel = context.WithDeadline(ctx, *job.DeadlineAt)
				}
				err := client.SubmitResult(submitCtx, job.ID, result)
				if cancel != nil {
					cancel()
				}
				if err != nil && ctx.Err() == nil {
					slog.Error("submit result", "job_id", job.ID, "error", err)
				}
			}
		})
	}
	wg.Wait()
}

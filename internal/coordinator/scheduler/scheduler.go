package scheduler

import (
	"context"
	"errors"
	"log/slog"
	"time"
)

const agentOfflineTimeout = 90 * time.Second

type Store interface {
	ScheduleDue(context.Context, time.Duration) error
}

type Scheduler struct {
	jobs     Store
	interval time.Duration
	logger   *slog.Logger
}

func NewScheduler(jobs Store, interval time.Duration, logger *slog.Logger) *Scheduler {
	return &Scheduler{jobs: jobs, interval: interval, logger: logger}
}

func (s *Scheduler) Run(ctx context.Context) error {
	if s.interval <= 0 {
		return errors.New("interval must be greater than zero")
	}
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()
	for ctx.Err() == nil {
		if err := s.jobs.ScheduleDue(ctx, agentOfflineTimeout); err != nil && ctx.Err() == nil {
			s.logger.Error("schedule checks", "error", err)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
	return nil
}

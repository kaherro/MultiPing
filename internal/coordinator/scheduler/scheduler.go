package scheduler

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/kaherro/MultiPing/internal/domain"
	"github.com/kaherro/MultiPing/internal/storage/postgres"
)

type Scheduler struct {
	sites *postgres.SiteRepo
	jobs *postgres.JobsRepo
	agents *postgres.AgentsRepo
	interval time.Duration
	logger *slog.Logger
}

func NewScheduler (sites *postgres.SiteRepo, jobs *postgres.JobsRepo, agents *postgres.AgentsRepo, 
	interval time.Duration, logger *slog.Logger) *Scheduler {
	return &Scheduler{
		sites: sites, 
		jobs: jobs,
		agents: agents,
		interval: interval,
		logger: logger,
	}
}

func (s *Scheduler) Run(ctx context.Context) error {
	if s.interval <= 0 {
		return fmt.Errorf("interval must be greater than zero")
	}

	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			s.logger.Info("scheduler stopped")
			return nil
		case <-ticker.C:
			agents, err := s.agents.List(ctx)
			if err != nil {
				return fmt.Errorf("load agents: %w", err)
			}
			sites, err := s.sites.List(ctx)
			if err != nil {
				return fmt.Errorf("load sites: %w", err)
			}
			for _, agent := range agents {
				for _, site := range sites {
					var job domain.Job
					job.AgentID = agent.ID
					job.SiteID = site.ID
					if err := s.jobs.Create(ctx, &job); err != nil {
						s.logger.Error("scheduler failed to add job", "error", err)
					}
				}
			}
		}
	}
}

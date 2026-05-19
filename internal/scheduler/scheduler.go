package scheduler

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/robfig/cron/v3"

	"github.com/felipe-heredia/backup-orchestrator/internal/config"
	"github.com/felipe-heredia/backup-orchestrator/internal/runner"
)

type Scheduler struct {
	cron   *cron.Cron
	runner *runner.Runner
	logger *slog.Logger
}

func New(runner *runner.Runner, logger *slog.Logger) *Scheduler {
	c := cron.New(cron.WithSeconds())
	return &Scheduler{cron: c, runner: runner, logger: logger}
}

func (s *Scheduler) RegisterJobs(jobs []config.JobConfig) error {
	for _, job := range jobs {
		_, err := s.cron.AddFunc(job.Schedule, func() {
			result := s.runner.Execute(context.Background(), job)

			if result == nil {
				s.logger.Error("job returned nil result", "job", job.Name)
				return
			}

			if result.Success {
				s.logger.Info("job completed", "job", job.Name, "duration", result.Duration)
			} else {
				s.logger.Error("job failed", "job", job.Name, "error", result.Error)
			}
		})
		if err != nil {
			return fmt.Errorf("registering job %s: %w", job.Name, err)
		}
	}

	return nil
}

func (s *Scheduler) Start() {
	s.cron.Start()
}

func (s *Scheduler) Stop() context.Context {
	return s.cron.Stop()
}

func (s *Scheduler) RegisterMaintenance(maintenance *config.MaintenanceConfig, retention *config.RetentionConfig) error {
	_, err := s.cron.AddFunc(maintenance.Schedule, func() {
		err := s.runner.RunMaintenance(context.Background(), *maintenance, retention)
		if err != nil {
			s.logger.Error("maintenance returned an error", "error", err)
			return
		}
	})
	if err != nil {
		return fmt.Errorf("registering maintenance job: %w", err)
	}

	return nil
}

package runner

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/felipe-heredia/backup-orchestrator/internal/config"
	"github.com/felipe-heredia/backup-orchestrator/internal/lock"
	"github.com/felipe-heredia/backup-orchestrator/internal/restic"
)

type Runner struct {
	restic  *restic.Client
	lockDir string
	logger  *slog.Logger
}

type Result struct {
	JobName  string
	Success  bool
	Attempts int
	Duration time.Duration
	Error    error
}

func NewRunner(restic *restic.Client, lockDir string, logger *slog.Logger) *Runner {
	return &Runner{
		restic:  restic,
		lockDir: lockDir,
		logger:  logger,
	}
}

func (r *Runner) Execute(ctx context.Context, job config.JobConfig) *Result {
	startTime := time.Now()

	lk, err := lock.Acquire(r.lockDir, job.Name)
	if err != nil {
		fmt.Printf("%v\n", err)
		r.logger.Warn("skipping job, already running", "job", job.Name, "error", err)
		return &Result{JobName: job.Name, Success: false, Attempts: 0, Duration: time.Since(startTime)}
	}

	defer lk.Release()

	var lastError error
	delay, _ := time.ParseDuration(job.Retry.Delay)

	for attempt := 1; attempt <= int(job.Retry.MaxAttempts); attempt++ {
		r.logger.Info("starting backup", "job", job.Name, "attempt", attempt)

		err := r.executeJob(ctx, job)
		if err == nil {
			return &Result{JobName: job.Name, Success: true, Attempts: attempt, Duration: time.Since(startTime)}
		}

		lastError = err
		r.logger.Error("backup failed", "job", job.Name, "attempt", attempt, "error", err)

		if attempt < int(job.Retry.MaxAttempts) {
			r.logger.Info("retry after delay", "delay", "delay")
			time.Sleep(delay)
		}

	}

	return &Result{
		JobName:  job.Name,
		Success:  false,
		Attempts: int(job.Retry.MaxAttempts),
		Duration: time.Since(startTime),
		Error:    lastError,
	}
}

func (r *Runner) executeJob(ctx context.Context, job config.JobConfig) error {
	_, err := r.restic.Backup(ctx, job.Directory.Path, job.Tags, job.Directory.Excludes)

	return err
}

func (r *Runner) RunMaintenance(ctx context.Context, maintenance config.MaintenanceConfig, retention *config.RetentionConfig) error {
	if maintenance.Forget && retention != nil {
		r.logger.Info("running retention policy")
		_, err := r.restic.Forget(ctx, *retention)
		if err != nil {
			return fmt.Errorf("forget failed: %w", err)
		}

		r.logger.Info("retention policy applied")
	}

	if maintenance.Check {
		r.logger.Info("running repository check")
		_, err := r.restic.Check(ctx)
		if err != nil {
			return fmt.Errorf("check failed: %w", err)
		}

		r.logger.Info("repository check passed")
	}

	return nil
}

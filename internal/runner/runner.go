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

	r.logger.Info("========== JOB START ==========", "job", job.Name, "type", job.Type)

	lk, err := lock.Acquire(r.lockDir, job.Name)
	if err != nil {
		r.logger.Warn("skipping job, already running", "job", job.Name, "error", err)
		result := &Result{
			JobName:  job.Name,
			Success:  false,
			Attempts: 0,
			Duration: time.Since(startTime),
		}
		r.logger.Info("========== JOB END ==========", "job", job.Name, "success", false, "error", err, "duration", result.Duration)
		return result
	}

	defer lk.Release()

	var lastError error
	delay, _ := time.ParseDuration(job.Retry.Delay)

	result := &Result{
		JobName: job.Name,
		Success: false,
	}

	for attempt := 1; attempt <= int(job.Retry.MaxAttempts); attempt++ {
		r.logger.Info("starting backup", "job", job.Name, "attempt", attempt)

		err := r.executeJob(ctx, job)
		if err == nil {
			result.Success = true
			result.Attempts = attempt
			result.Duration = time.Since(startTime)
			r.logger.Info("job succeeded", "job", job.Name, "attempt", attempt)
			r.logger.Info("========== JOB END ==========", "job", job.Name, "success", true, "attempts", attempt, "duration", result.Duration)
			return result
		}

		lastError = err
		r.logger.Error("backup failed", "job", job.Name, "attempt", attempt, "error", err)

		if attempt < int(job.Retry.MaxAttempts) {
			r.logger.Info("retry after delay", "delay", delay.String())
			time.Sleep(delay)
		}
	}

	result.Attempts = int(job.Retry.MaxAttempts)
	result.Duration = time.Since(startTime)
	result.Error = lastError

	r.logger.Info("========== JOB END ==========", "job", job.Name, "success", false, "attempts", result.Attempts, "error", lastError, "duration", result.Duration)
	return result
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

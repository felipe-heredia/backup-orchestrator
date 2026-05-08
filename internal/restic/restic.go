package restic

import (
	"context"
	"log/slog"
	"os"
	"os/exec"

	"github.com/felipe-heredia/backup-orchestrator/internal/config"
)

type Client struct {
	binary       string
	repository   string
	passwordFile string
	env          map[string]string
	dryRun       bool
	logger       *slog.Logger
}

func NewClient(cfg config.ResticConfig, logger *slog.Logger, dryRun bool) Client {
	return Client{
		binary:     cfg.Binary,
		repository: cfg.Repository,
		env:        nil,
		dryRun:     dryRun,
		logger:     logger,
	}
}

func (c *Client) run(ctx context.Context, args ...string) error {
	cmdArgs := append([]string{"-r", c.repository}, args...)
	cmd := exec.CommandContext(ctx, c.binary, cmdArgs...)

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}

func (c *Client) Snapshots(ctx context.Context) (err error) {
	return c.run(ctx, "snapshots", "-v")
}

func (c *Client) Backup(ctx context.Context, path string, dryRun bool, tags []string, excludes []string) error {
	args := []string{"backup", path}

	for _, tag := range tags {
		args = append(args, "--tag", tag)
	}

	for _, exclude := range excludes {
		args = append(args, "--exclude", exclude)
	}

	if dryRun {
		args = append(args, "--dry-run")
	}

	args = append(args, "-vv")

	err := c.run(ctx, args...)

	return err
}

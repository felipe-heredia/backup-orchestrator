package restic

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"strconv"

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

func NewClient(cfg config.ResticConfig, logger *slog.Logger, dryRun bool) *Client {
	return &Client{
		binary:     cfg.Binary,
		repository: cfg.Repository,
		env:        nil,
		dryRun:     dryRun,
		logger:     logger,
	}
}

func (c *Client) run(ctx context.Context, args ...string) (string, error) {
	cmdArgs := append([]string{"-r", c.repository}, args...)
	cmd := exec.CommandContext(ctx, c.binary, cmdArgs...)

	var buf bytes.Buffer

	cmd.Stdout = io.MultiWriter(os.Stdout, &buf)
	cmd.Stderr = io.MultiWriter(os.Stderr, &buf)

	err := cmd.Run()
	return buf.String(), err
}

func (c *Client) Snapshots(ctx context.Context) (string, error) {
	return c.run(ctx, "snapshots", "-v")
}

func (c *Client) Backup(ctx context.Context, path string, tags []string, excludes []string) (string, error) {
	args := []string{"backup", path}

	for _, tag := range tags {
		args = append(args, "--tag", tag)
	}

	for _, exclude := range excludes {
		args = append(args, "--exclude", exclude)
	}

	if c.dryRun {
		args = append(args, "--dry-run")
	}

	args = append(args, "-vv")

	stdout, err := c.run(ctx, args...)

	return stdout, err
}

func (c *Client) Forget(ctx context.Context, retention config.RetentionConfig) (string, error) {
	args := []string{
		"forget",
		"--keep-daily", strconv.Itoa(int(retention.KeepDaily)),
		"--keep-weekly", strconv.Itoa(int(retention.KeepMonthly)),
		"--keep-monthly", strconv.Itoa(int(retention.KeepMonthly)),
		"--prune",
	}

	return c.run(ctx, args...)
}

func (c *Client) Check(ctx context.Context) (string, error) {
	return c.run(ctx, "check")
}

package restic

import (
	"bytes"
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

func (c *Client) run(ctx context.Context, args ...string) (err error) {
	cmdArgs := append([]string{"-r", c.repository}, args...)
	cmd := exec.CommandContext(ctx, c.binary, cmdArgs...)

	cmd.Env = append(os.Environ(), "")
	output, err := cmd.CombinedOutput()

	var b bytes.Buffer
	b.Write(output)
	b.WriteTo(os.Stdout)

	if err != nil {
		return err
	}

	return nil
}

func (c *Client) Snapshots(ctx context.Context) (err error) {
	return c.run(ctx, "snapshots", "-v")
}

func (c *Client) Backup(ctx context.Context, path string, tags []string, excludes []string) error {
	args := []string{"backup", path}

	for _, tag := range tags {
		args = append(args, "--tag", tag)
	}

	for _, exclude := range excludes {
		args = append(args, "--exclude", exclude)
	}
	args = append(args, "-vv", "--dry-run")

	err := c.run(ctx, args...)

	return err
}

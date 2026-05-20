package restic

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"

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

	stdoutPipe, _ := cmd.StdoutPipe()
	stderrPipe, _ := cmd.StderrPipe()

	var stdoutBuf, stderrBuf bytes.Buffer
	var wg sync.WaitGroup
	wg.Add(2)

	scan := func(pipe io.Reader, buf *bytes.Buffer, level slog.Level, out *os.File) {
		defer wg.Done()
		tee := io.TeeReader(pipe, buf)
		scanner := bufio.NewScanner(tee)
		for scanner.Scan() {
			line := scanner.Text()
			if strings.TrimSpace(line) != "" {
				c.logger.Log(ctx, level, line)
			}
			fmt.Fprintln(out, line)
		}
	}

	c.logger.Info("--- restic command start ---", "command", strings.Join(cmdArgs, " "))
	cmd.Start()

	go scan(stdoutPipe, &stdoutBuf, slog.LevelInfo, os.Stdout)
	go scan(stderrPipe, &stderrBuf, slog.LevelError, os.Stderr)

	err := cmd.Wait()
	wg.Wait()

	c.logger.Info("--- restic command end ---", "error", err)

	return stdoutBuf.String() + stderrBuf.String(), err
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

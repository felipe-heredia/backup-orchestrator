package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"

	"github.com/felipe-heredia/backup-orchestrator/internal/config"
	"github.com/felipe-heredia/backup-orchestrator/internal/logging"
	"github.com/felipe-heredia/backup-orchestrator/internal/restic"
	"github.com/felipe-heredia/backup-orchestrator/internal/runner"
	"github.com/felipe-heredia/backup-orchestrator/internal/scheduler"
)

func main() {
	configPath := flag.String("config", "config.yaml", "path to config file")
	validate := flag.Bool("validate", false, "the application should only validate the config")
	dryRun := flag.Bool("dry-run", false, "the application should run on dry mode")
	runNow := flag.String("run-now", "", "job name to run now")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	cfg.ApplyDefault()

	if err := cfg.Validate(); err != nil {
		log.Fatalf("Invalid config: %v", err)
	}

	if *validate {
		fmt.Println("Config validated. Everything is fine!")
		return
	}

	if err := godotenv.Load(cfg.Restic.EnvFile); err != nil {
		log.Fatalf("Failed to load env file: %v", err)
	}

	logger, err := logging.Setup(cfg.Logging.Level, cfg.Logging.File)
	if err != nil {
		log.Fatalf("Failed to setup logging: %v", err)
	}

	logger.Info("backup orchestrator started",
		"config", *configPath,
		"jobs", len(cfg.Jobs),
	)

	fmt.Printf("Loaded %d jobs.\n", len(cfg.Jobs))
	restic := restic.NewClient(cfg.Restic, logger, *dryRun)

	runner := runner.NewRunner(restic, cfg.Lock.Dir, logger)
	scheduler := scheduler.New(runner, logger)

	if *runNow != "" {
		for _, job := range cfg.Jobs {
			if job.Name == *runNow {
				result := runner.Execute(context.Background(), job)
				if !result.Success {
					log.Fatalf("Job %s failed: %v", job.Name, result.Error)
				}
				fmt.Printf("Job %s completed in %s\n", job.Name, result.Duration)
				return
			}
		}
	}

	if err := scheduler.RegisterJobs(cfg.Jobs); err != nil {
		log.Fatalf("Failed to register jobs: %v", err)
	}

	scheduler.Start()
	logger.Info("scheduler started, waiting for jobs")

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	sig := <-sigChan
	logger.Info("received shutdown signal", "signal", sig)

	ctx := scheduler.Stop()
	<-ctx.Done()

	logger.Info("shutdown complete")
}

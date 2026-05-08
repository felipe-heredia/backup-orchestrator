package main

import (
	"context"
	"flag"
	"fmt"
	"log"

	"github.com/joho/godotenv"

	"github.com/felipe-heredia/backup-orchestrator/internal/config"
	"github.com/felipe-heredia/backup-orchestrator/internal/logging"
	"github.com/felipe-heredia/backup-orchestrator/internal/restic"
)

func main() {
	configPath := flag.String("config", "config.yaml", "path to config file")
	validate := flag.Bool("validate", false, "the application should only validate the config")
	dryRun := flag.Bool("dry-run", false, "the application should run on dry mode")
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

	fmt.Printf("Loaded %d jobs:\n", len(cfg.Jobs))
	restic := restic.NewClient(cfg.Restic, logger, *dryRun)

	for _, job := range cfg.Jobs {
		fmt.Printf(" - %s (type=%s, schedule=%s)\n", job.Name, job.Type, job.Schedule)

		if job.Type == "directory" {
			fmt.Printf("starting job %s directory backup process!\n\n", job.Name)
			if _, err := restic.Backup(context.Background(), job.Directory.Path, job.Tags, job.Directory.Excludes); err != nil {
				log.Fatalf("Failed to backup job %s: %v", job.Name, err)
			}
			fmt.Printf("finished job %s directory backup process!\n\n", job.Name)
		}
	}
}

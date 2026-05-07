package main

import (
	"context"
	"flag"
	"fmt"
	"log"

	"github.com/joho/godotenv"

	"github.com/felipe-heredia/backup-orchestrator/internal/config"
	"github.com/felipe-heredia/backup-orchestrator/internal/logging"
)

func main() {
	configPath := flag.String("config", "config.yaml", "path to config file")
	validate := flag.Bool("validate", false, "the application should only validate the config")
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

	godotenv.Load(cfg.Restic.EnvFile)

	logger, err := logging.Setup(cfg.Logging.Level, cfg.Logging.File)
	if err != nil {
		log.Fatalf("Failed to setup logging: %v", err)
	}

	logger.Info("backup orchestrator started",
		"config", *configPath,
		"jobs", len(cfg.Jobs),
	)

	fmt.Printf("Loaded %d jobs:\n", len(cfg.Jobs))
	for _, job := range cfg.Jobs {
		fmt.Printf(" - %s (type=%s, schedule=%s)\n", job.Name, job.Type, job.Schedule)
	}
}

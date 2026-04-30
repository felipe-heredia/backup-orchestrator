package main

import (
	"fmt"
	"log"

	"github.com/felipe-heredia/backup-orchestrator/internal/config"
)

func main() {
	cfg, err := config.Load("test.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	fmt.Println("Config loaded successfully")

	err = cfg.Validate()
	if err != nil {
		log.Fatalf("Failed to validate data: %v", err)
	}
}

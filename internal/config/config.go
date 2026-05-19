package config

import (
	"fmt"
	"os"

	"go.yaml.in/yaml/v4"
)

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing config YAML: %w", err)
	}

	return &cfg, nil
}

func (c *Config) Validate() error {
	if c.Restic.Repository == "" {
		return fmt.Errorf("restic.repository is required")
	}

	if len(c.Jobs) == 0 {
		return fmt.Errorf("at least one job must be configured")
	}

	for i, job := range c.Jobs {
		if err := job.Validate(); err != nil {
			return fmt.Errorf("job[%d] (%s): %w", i, job.Name, err)
		}
	}

	if c.Maintenance != nil {
		if c.Maintenance.Schedule == "" {
			return fmt.Errorf("maintenance.schedule is required when maintenance is configured")
		}

		if c.Maintenance.Forget && c.Retention == nil {
			return fmt.Errorf("retention config is required when maintenance.forget is enabled")
		}
	}

	return nil
}

func (job *JobConfig) Validate() error {
	if job.Name == "" {
		return fmt.Errorf("job.name is required")
	}

	if job.Type == "" {
		return fmt.Errorf("job.type is required")
	}

	if job.Type == "directory" {
		if job.Directory == nil {
			return fmt.Errorf("job.directory is required")
		}
	}

	if job.Type == "postgre" {
		if job.Postgre == nil {
			return fmt.Errorf("job.postgre is required")
		}
	}

	if job.Type == "sqlite" {
		if job.SqLite == nil {
			return fmt.Errorf("job.sqlite is required")
		}
	}

	if job.Schedule == "" {
		return fmt.Errorf("job.schedule is required")
	}

	return nil
}

func (c *Config) ApplyDefault() {
	if c.Restic.Binary == "" {
		c.Restic.Binary = "restic"
	}

	if c.Logging.MaxSizeMb == nil {
		maxSizeMb := uint8(1)
		c.Logging.MaxSizeMb = &maxSizeMb
	}

	if c.Logging.MaxBackups == nil {
		maxBackups := uint8(3)
		c.Logging.MaxBackups = &maxBackups
	}
}

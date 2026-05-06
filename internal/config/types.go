package config

type Config struct {
	Restic    ResticConfig     `yaml:"restic"`
	Retention *RetentionConfig `yaml:"retention"`
	Logging   LoggingConfig    `yaml:"logging"`
	Lock      LockConfig       `yaml:"lock"`
	Jobs      []JobConfig      `yaml:"jobs"`
}

type ResticConfig struct {
	Binary       string            `yaml:"binary"`
	Repository   string            `yaml:"repository"`
	PasswordFile string            `yaml:"password_file"`
	Env          map[string]string `yaml:"env"`
}

type RetentionConfig struct {
	KeepDaily   uint8 `yaml:"keep_daily"`
	KeepWeekly  uint8 `yaml:"keep_weekly"`
	KeepMonthly uint8 `yaml:"keep_monthly"`
}

type LoggingConfig struct {
	Level      string `yaml:"level"`
	File       string `yaml:"file"`
	MaxSizeMb  *uint8 `yaml:"max_size_mb"`
	MaxBackups *uint8 `yaml:"max_backups"`
}

type LockConfig struct {
	Dir string `yaml:"dir"`
}

type JobConfig struct {
	Name     string         `yaml:"name"`
	Type     string         `yaml:"type"`
	Schedule string         `yaml:"schedule"`
	Retry    JobConfigRetry `yaml:"retry"`
	Tags     []string       `yaml:"tags"`

	Postgre   *JobConfigPostgre   `yaml:"postgre"`
	Directory *JobConfigDirectory `yaml:"directory"`
	SqLite    *JobConfigSqLite    `yaml:"sqlite"`
}

type JobConfigRetry struct {
	MaxAttempts uint8  `yaml:"max_attempts"`
	Delay       string `yaml:"delay"`
}

type JobConfigPostgre struct {
	Container string `yaml:"container"`
	Database  string `yaml:"database"`
	User      string `yaml:"user"`
}

type JobConfigDirectory struct {
	Path     string   `yaml:"path"`
	Excludes []string `yaml:"excludes"`
}

type JobConfigSqLite struct {
	Path string `yaml:"path"`
}

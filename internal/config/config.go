package config

import (
	"fmt"
	"os"

	"github.com/spf13/viper"
)

// Config holds all application configuration
type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	JWT      JWTConfig      `mapstructure:"jwt"`
	Git      GitConfig      `mapstructure:"git"`
	CI       CIConfig       `mapstructure:"ci"`
}

// ServerConfig holds HTTP server configuration
type ServerConfig struct {
	Port         int `mapstructure:"port"`
	ReadTimeout  int `mapstructure:"read_timeout"`
	WriteTimeout int `mapstructure:"write_timeout"`
}

// DatabaseConfig holds database configuration
type DatabaseConfig struct {
	Type       string         `mapstructure:"type"` // "postgres" or "mssql"
	PostgreSQL PostgresConfig `mapstructure:"postgresql"`
	MSSQL      MSSQLConfig    `mapstructure:"mssql"`
}

// PostgresConfig holds PostgreSQL specific configuration
type PostgresConfig struct {
	Host         string `mapstructure:"host"`
	Port         int    `mapstructure:"port"`
	User         string `mapstructure:"user"`
	Password     string `mapstructure:"password"`
	Database     string `mapstructure:"database"`
	SSLMode      string `mapstructure:"ssl_mode"`
	MaxConns     int    `mapstructure:"max_conns"`
	MinConns     int    `mapstructure:"min_conns"`
	MaxIdleTime  int    `mapstructure:"max_idle_time"`
}

// MSSQLConfig holds MSSQL specific configuration
type MSSQLConfig struct {
	Host         string `mapstructure:"host"`
	Port         int    `mapstructure:"port"`
	User         string `mapstructure:"user"`
	Password     string `mapstructure:"password"`
	Database     string `mapstructure:"database"`
	Encrypt      bool   `mapstructure:"encrypt"`
	MaxConns     int    `mapstructure:"max_conns"`
	MaxIdleTime  int    `mapstructure:"max_idle_time"`
}

// JWTConfig holds JWT configuration
type JWTConfig struct {
	Secret          string `mapstructure:"secret"`
	ExpirationHours int    `mapstructure:"expiration_hours"`
}

// GitConfig holds Git repository configuration
type GitConfig struct {
	RepoPath     string `mapstructure:"repo_path"`
	MaxRepoSize  int64  `mapstructure:"max_repo_size_mb"`
}

// CIConfig holds CI/CD configuration
type CIConfig struct {
	Enabled        bool   `mapstructure:"enabled"`
	MaxConcurrent  int    `mapstructure:"max_concurrent_jobs"`
	WorkspacePath  string `mapstructure:"workspace_path"`
	DefaultTimeout int    `mapstructure:"default_timeout_minutes"`
}

// Load reads configuration from file and environment variables
func Load() (*Config, error) {
	v := viper.New()

	// Set default values
	setDefaults(v)

	// Config file path
	configPath := os.Getenv("GITDOCK_CONFIG")
	if configPath == "" {
		configPath = "./config.yaml"
	}

	v.SetConfigFile(configPath)
	v.SetConfigType("yaml")

	// Read config file if exists
	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("error reading config file: %w", err)
		}
		// Config file not found, use defaults and env vars
	}

	// Override with environment variables
	v.AutomaticEnv()
	v.SetEnvPrefix("GITDOCK")

	var config Config
	if err := v.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("unable to decode config: %w", err)
	}

	// Validate configuration
	if err := validate(&config); err != nil {
		return nil, err
	}

	return &config, nil
}

func setDefaults(v *viper.Viper) {
	// Server defaults
	v.SetDefault("server.port", 8080)
	v.SetDefault("server.read_timeout", 30)
	v.SetDefault("server.write_timeout", 30)

	// Database defaults
	v.SetDefault("database.type", "postgres")
	v.SetDefault("database.postgresql.host", "localhost")
	v.SetDefault("database.postgresql.port", 5432)
	v.SetDefault("database.postgresql.ssl_mode", "disable")
	v.SetDefault("database.postgresql.max_conns", 10)
	v.SetDefault("database.postgresql.min_conns", 2)
	v.SetDefault("database.postgresql.max_idle_time", 300)

	v.SetDefault("database.mssql.host", "localhost")
	v.SetDefault("database.mssql.port", 1433)
	v.SetDefault("database.mssql.encrypt", false)
	v.SetDefault("database.mssql.max_conns", 10)
	v.SetDefault("database.mssql.max_idle_time", 300)

	// JWT defaults
	v.SetDefault("jwt.expiration_hours", 24)

	// Git defaults
	v.SetDefault("git.repo_path", "./repositories")
	v.SetDefault("git.max_repo_size_mb", 500)

	// CI defaults
	v.SetDefault("ci.enabled", true)
	v.SetDefault("ci.max_concurrent_jobs", 5)
	v.SetDefault("ci.workspace_path", "./ci-workspace")
	v.SetDefault("ci.default_timeout_minutes", 30)
}

func validate(cfg *Config) error {
	if cfg.Database.Type != "postgres" && cfg.Database.Type != "mssql" {
		return fmt.Errorf("invalid database type: %s (must be 'postgres' or 'mssql')", cfg.Database.Type)
	}

	if cfg.JWT.Secret == "" {
		return fmt.Errorf("JWT secret is required")
	}

	if cfg.Server.Port < 1 || cfg.Server.Port > 65535 {
		return fmt.Errorf("invalid server port: %d", cfg.Server.Port)
	}

	return nil
}

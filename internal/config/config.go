package config

import (
	"time"
)

// Config represents the complete application configuration
type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Logging  LoggingConfig  `mapstructure:"logging"`
	Ceph     CephConfig     `mapstructure:"ceph"`
	Shutdown ShutdownConfig `mapstructure:"shutdown"`
}

// ServerConfig contains server-specific settings
type ServerConfig struct {
	Name    string `mapstructure:"name"`
	Version string `mapstructure:"version"`
}

// LoggingConfig contains logging settings
type LoggingConfig struct {
	Level  string `mapstructure:"level"`  // debug, info, warn, error
	Format string `mapstructure:"format"` // json, text
}

// CephConfig contains Ceph cluster connection settings
type CephConfig struct {
	Monitors    []string `mapstructure:"monitors"`
	ConfigFile  string   `mapstructure:"config_file"`
	KeyringPath string   `mapstructure:"keyring_path"`
	ClientID    string   `mapstructure:"client_id"`
	DefaultPool string   `mapstructure:"default_pool"`
}

// ShutdownConfig contains graceful shutdown settings
type ShutdownConfig struct {
	Timeout time.Duration `mapstructure:"timeout"`
}

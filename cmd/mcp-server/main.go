package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/jneo8/ceph-mcp-server/internal/config"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	// Build-time version information (set via -ldflags)
	version   = "dev"
	commit    = "none"
	buildDate = "unknown"
)

func main() {
	if err := newRootCommand().Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

// newRootCommand creates the root cobra command
func newRootCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "mcp-server",
		Short: "Ceph MCP Server - Model Context Protocol server for Ceph",
		Long: `Ceph MCP Server provides a Model Context Protocol (MCP) interface
to Ceph storage infrastructure, enabling AI assistants and other MCP clients
to interact with Ceph resources through a standardized interface.`,
		SilenceUsage:  true,
		SilenceErrors: true,
		CompletionOptions: cobra.CompletionOptions{
			DisableDefaultCmd: true,
		},
	}

	// Global/Persistent flags (available to all subcommands)
	cmd.PersistentFlags().String("config", "", "config file path (default searches ~/.ceph-mcp-server.yaml, /etc/ceph-mcp-server/config.yaml)")
	cmd.PersistentFlags().String("log-level", "info", "log level (debug, info, warn, error)")

	// Bind persistent flags to viper
	if err := viper.BindPFlag("logging.level", cmd.PersistentFlags().Lookup("log-level")); err != nil {
		fmt.Fprintf(os.Stderr, "Error binding log-level flag: %v\n", err)
		os.Exit(1)
	}

	// Add subcommands
	cmd.AddCommand(newServeCommand())
	cmd.AddCommand(newVersionCommand())

	return cmd
}

// initConfig initializes viper configuration
func initConfig() error {
	// Set config file name and type
	viper.SetConfigName(".ceph-mcp-server")
	viper.SetConfigType("yaml")

	// Add config search paths
	viper.AddConfigPath(".") // Current directory
	if home, err := os.UserHomeDir(); err == nil {
		viper.AddConfigPath(home)                            // Home directory
		viper.AddConfigPath(fmt.Sprintf("%s/.config", home)) // XDG config
	}
	viper.AddConfigPath("/etc/ceph-mcp-server") // System-wide config

	// Enable environment variable support
	viper.SetEnvPrefix("CEPHMCP") // CEPHMCP_LOG_LEVEL, etc.
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_", "-", "_"))
	viper.AutomaticEnv()

	// Manually bind Ceph environment variables
	// Supports both standard CEPH_* and CEPHMCP_CEPH_* prefixes
	envBindings := map[string][]string{
		"ceph.monitors":     {"CEPH_MONITORS", "CEPHMCP_CEPH_MONITORS"},
		"ceph.key":          {"CEPH_KEY", "CEPHMCP_CEPH_KEY"},
		"ceph.client_id":    {"CEPH_CLIENT_ID", "CEPHMCP_CEPH_CLIENT_ID"},
		"ceph.default_pool": {"CEPH_DEFAULT_POOL", "CEPHMCP_CEPH_DEFAULT_POOL"},
	}
	for key, envVars := range envBindings {
		// viper.BindEnv takes key as first arg, then env var names
		args := append([]string{key}, envVars...)
		if err := viper.BindEnv(args...); err != nil {
			return fmt.Errorf("binding env %s: %w", key, err)
		}
	}

	// Bind MCP settings with CEPHMCP_ prefix (without _MCP_ in the middle)
	mcpBindings := map[string]string{
		"mcp.transport.type":    "CEPHMCP_TRANSPORT_TYPE",
		"mcp.transport.host":    "CEPHMCP_TRANSPORT_HOST",
		"mcp.transport.port":    "CEPHMCP_TRANSPORT_PORT",
		"mcp.transport.timeout": "CEPHMCP_TRANSPORT_TIMEOUT",
	}
	for key, env := range mcpBindings {
		if err := viper.BindEnv(key, env); err != nil {
			return fmt.Errorf("binding env %s: %w", key, err)
		}
	}

	// Bind logging settings
	if err := viper.BindEnv("logging.level", "CEPHMCP_LOGGING_LEVEL"); err != nil {
		return fmt.Errorf("binding logging.level: %w", err)
	}

	// Set defaults using viper
	setDefaults()

	// Read config file if exists (not finding it is not an error)
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return fmt.Errorf("reading config file: %w", err)
		}
	}

	return nil
}

// setDefaults sets default values in viper
func setDefaults() {
	// Ceph defaults
	viper.SetDefault("ceph.client_id", "admin")

	// MCP defaults
	viper.SetDefault("mcp.transport.type", "stdio")
	viper.SetDefault("mcp.transport.port", 8080)
	viper.SetDefault("mcp.transport.host", "localhost")
	viper.SetDefault("mcp.transport.timeout", 30*time.Second)

	// Server defaults
	viper.SetDefault("server.name", "ceph-mcp-server")
	viper.SetDefault("server.version", "0.1.0")

	// Logging defaults
	viper.SetDefault("logging.level", "info")
	viper.SetDefault("logging.format", "text")

	// Shutdown defaults
	viper.SetDefault("shutdown.timeout", 10*time.Second)
}

// loadConfig loads and validates configuration from all sources
func loadConfig() (*config.Config, error) {
	// Initialize viper configuration
	if err := initConfig(); err != nil {
		return nil, err
	}

	// Unmarshal into config struct
	var cfg config.Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unmarshaling config: %w", err)
	}

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("configuration validation failed: %w", err)
	}

	return &cfg, nil
}

// setupContext creates a context that cancels on SIGINT/SIGTERM
func setupContext() context.Context {
	ctx, cancel := context.WithCancel(context.Background())

	// Handle graceful shutdown signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM, syscall.SIGINT)

	go func() {
		sig := <-sigChan
		fmt.Fprintf(os.Stderr, "\nReceived signal %v, shutting down gracefully...\n", sig)
		cancel()
	}()

	return ctx
}

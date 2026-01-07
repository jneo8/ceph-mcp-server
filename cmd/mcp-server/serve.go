package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/jneo8/ceph-mcp-server/internal/app"
	"github.com/jneo8/ceph-mcp-server/internal/config"
	"github.com/rs/zerolog/log"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func newServeCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Start the MCP server",
		Long: `Start the Ceph MCP server and begin listening for MCP client connections.

The server will use the configured transport (stdio or http) to communicate
with MCP clients and provide access to Ceph resources, tools, and prompts.`,
		RunE: runServe,
	}

	// Serve-specific flags
	cmd.Flags().String("transport", "stdio", "transport type (stdio, http)")
	cmd.Flags().Int("port", 8080, "port for http transport")
	cmd.Flags().String("host", "localhost", "host for http transport")
	cmd.Flags().Duration("transport-timeout", 30*time.Second, "transport timeout")

	// Ceph connection flags (can override config file)
	cmd.Flags().StringSlice("ceph-monitors", []string{}, "Ceph monitor addresses (host:port)")
	cmd.Flags().String("ceph-key", "", "Ceph authentication key")
	cmd.Flags().String("ceph-client-id", "admin", "Ceph client ID")
	cmd.Flags().String("ceph-default-pool", "", "Default Ceph pool")

	// Bind flags to viper
	flagBindings := map[string]string{
		"mcp.transport.type":    "transport",
		"mcp.transport.port":    "port",
		"mcp.transport.host":    "host",
		"mcp.transport.timeout": "transport-timeout",
		"ceph.monitors":         "ceph-monitors",
		"ceph.key":              "ceph-key",
		"ceph.client_id":        "ceph-client-id",
		"ceph.default_pool":     "ceph-default-pool",
	}
	for key, flag := range flagBindings {
		if err := viper.BindPFlag(key, cmd.Flags().Lookup(flag)); err != nil {
			fmt.Fprintf(os.Stderr, "Error binding flag %s: %v\n", flag, err)
			os.Exit(1)
		}
	}

	return cmd
}

func runServe(cmd *cobra.Command, args []string) error {
	// Setup context with signal handling
	ctx := setupContext()

	// Load configuration
	cfg, err := loadConfig()
	if err != nil {
		return err
	}

	// Setup logger based on configuration
	config.SetupLogger(cfg.Logging.Level)

	log.Info().Msg("Starting Ceph MCP Server...")

	// Create application instance with manual DI
	application, err := app.NewApp(cfg)
	if err != nil {
		return fmt.Errorf("creating application: %w", err)
	}

	// Run the application (blocking)
	runErr := application.Run(ctx)

	// Always attempt graceful shutdown, even if Run returned an error
	// Create a new context with timeout for shutdown
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := application.Shutdown(shutdownCtx); err != nil {
		log.Error().Err(err).Msg("Error during shutdown")
		if runErr != nil {
			return fmt.Errorf("running application: %w (shutdown also failed: %v)", runErr, err)
		}
		return fmt.Errorf("shutting down application: %w", err)
	}

	// If runErr is context.Canceled, it's a normal shutdown
	if runErr != nil && runErr != context.Canceled {
		return fmt.Errorf("running application: %w", runErr)
	}

	log.Info().Msg("Server stopped gracefully")
	return nil
}

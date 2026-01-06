package app

import (
	"context"
	"fmt"

	"github.com/jneo8/ceph-mcp-server/internal/ceph"
	"github.com/jneo8/ceph-mcp-server/internal/config"
	"github.com/jneo8/ceph-mcp-server/internal/mcp"
	"github.com/rs/zerolog/log"
)

// App represents the application with all dependencies
type App struct {
	config     *config.Config
	cephClient ceph.Client
	mcpServer  *mcp.Server
}

// NewApp creates a new application instance with manual DI
func NewApp(cfg *config.Config) (*App, error) {
	log.Info().Msg("Initializing application")

	// Create Ceph client
	cephClient := ceph.NewClient(&cfg.Ceph)
	log.Info().Msg("Ceph client initialized successfully")

	// Create MCP server
	mcpServer, err := mcp.NewServer(cfg, cephClient)
	if err != nil {
		return nil, fmt.Errorf("creating MCP server: %w", err)
	}

	log.Info().Msg("MCP server initialized successfully")

	return &App{
		config:     cfg,
		cephClient: cephClient,
		mcpServer:  mcpServer,
	}, nil
}

// Run starts the application (blocking)
func (a *App) Run(ctx context.Context) error {
	log.Info().Msg("Starting application")

	// Start MCP server (blocking)
	if err := a.mcpServer.Start(ctx); err != nil {
		return fmt.Errorf("starting MCP server: %w", err)
	}

	log.Info().Msg("Application context cancelled")
	return ctx.Err()
}

// Shutdown gracefully shuts down the application
func (a *App) Shutdown(ctx context.Context) error {
	log.Info().Msg("Shutting down application")

	// Stop MCP server
	if a.mcpServer != nil {
		if err := a.mcpServer.Shutdown(ctx); err != nil {
			log.Error().Err(err).Msg("Error stopping MCP server")
		}
	}

	// Disconnect Ceph client
	if a.cephClient != nil {
		if err := a.cephClient.Disconnect(); err != nil {
			log.Error().Err(err).Msg("Error disconnecting Ceph client")
			return fmt.Errorf("disconnecting Ceph client: %w", err)
		}
	}

	log.Info().Msg("Application shutdown complete")
	return nil
}

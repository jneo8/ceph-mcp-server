package mcp

import (
	"context"
	"fmt"

	"github.com/jneo8/ceph-mcp-server/internal/ceph"
	"github.com/jneo8/ceph-mcp-server/internal/config"
	"github.com/jneo8/ceph-mcp-server/internal/mcp/handlers"
	"github.com/mark3labs/mcp-go/server"
	"github.com/rs/zerolog/log"
)

// Server represents the MCP server with all its dependencies
type Server struct {
	config     *config.Config
	cephClient ceph.Client
	mcpServer  *server.MCPServer
	handlers   []handlers.Handler
}

// NewServer creates a new MCP server instance
func NewServer(cfg *config.Config, cephClient ceph.Client) (*Server, error) {
	log.Info().
		Str("server_name", cfg.Server.Name).
		Str("server_version", cfg.Server.Version).
		Msg("Creating MCP server")

	// Create MCP server with tool capabilities
	mcpServer := server.NewMCPServer(
		cfg.Server.Name,
		cfg.Server.Version,
		server.WithToolCapabilities(true),
	)

	// Create handlers
	healthHandler := handlers.NewHealthHandler(cephClient)
	poolsHandler := handlers.NewPoolsHandler(cephClient)
	rbdHandler := handlers.NewRBDHandler(cephClient)

	handlerList := []handlers.Handler{
		healthHandler,
		poolsHandler,
		rbdHandler,
	}

	// Create server instance
	s := &Server{
		config:     cfg,
		cephClient: cephClient,
		mcpServer:  mcpServer,
		handlers:   handlerList,
	}

	// Register tools from all handlers
	// Note: read-only mode is false for now (can be added to config later)
	readOnly := false
	for _, handler := range handlerList {
		if err := handler.RegisterTools(mcpServer, readOnly); err != nil {
			return nil, fmt.Errorf("registering tools: %w", err)
		}
	}

	log.Info().
		Int("tools_count", len(mcpServer.ListTools())).
		Msg("MCP server created successfully")

	return s, nil
}

// Start starts the MCP server using stdio transport
func (s *Server) Start(ctx context.Context) error {
	log.Info().Msg("Starting MCP server with stdio transport")

	// Connect to Ceph cluster
	if err := s.cephClient.Connect(ctx); err != nil {
		// Log warning but continue - stub client will return mock data
		log.Warn().Err(err).Msg("Failed to connect to Ceph cluster (using stub)")
	}

	// Use mark3labs/mcp-go's built-in stdio server
	// This is a blocking call that reads from stdin and writes to stdout
	if err := server.ServeStdio(s.mcpServer); err != nil {
		log.Error().Err(err).Msg("Stdio server error")
		return err
	}

	return nil
}

// Shutdown gracefully shuts down the MCP server
func (s *Server) Shutdown(ctx context.Context) error {
	log.Info().Msg("Shutting down MCP server")

	// Disconnect from Ceph cluster
	if err := s.cephClient.Disconnect(); err != nil {
		log.Error().Err(err).Msg("Error disconnecting from Ceph cluster")
	}

	log.Info().Msg("MCP server shutdown complete")
	return nil
}

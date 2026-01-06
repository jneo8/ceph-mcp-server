package handlers

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jneo8/ceph-mcp-server/internal/ceph"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/rs/zerolog/log"
)

// HealthHandler handles cluster health-related MCP tool execution requests
type HealthHandler struct {
	cephClient ceph.Client
}

// NewHealthHandler creates a new health handler
func NewHealthHandler(cephClient ceph.Client) *HealthHandler {
	return &HealthHandler{
		cephClient: cephClient,
	}
}

// HandleClusterHealth handles the ceph_cluster_health tool
func (h *HealthHandler) HandleClusterHealth(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	log.Debug().Msg("Executing ceph_cluster_health tool")

	health, err := h.cephClient.GetClusterHealth(ctx)
	if err != nil {
		log.Error().Err(err).Msg("Failed to get cluster health")
		return mcp.NewToolResultError(fmt.Sprintf("Failed to get cluster health: %v", err)), nil
	}

	// Convert to JSON
	data, err := json.Marshal(health)
	if err != nil {
		log.Error().Err(err).Msg("Failed to marshal health data")
		return mcp.NewToolResultError(fmt.Sprintf("Failed to marshal health data: %v", err)), nil
	}

	log.Debug().
		Str("status", health.Status).
		Msg("Cluster health retrieved successfully")

	return mcp.NewToolResultText(string(data)), nil
}

// RegisterTools registers all health-related tools with the MCP server
func (h *HealthHandler) RegisterTools(mcpServer *server.MCPServer, readOnly bool) error {
	log.Debug().
		Bool("read_only", readOnly).
		Msg("Registering health tools")

	tools := h.getToolDefinitions()

	registeredCount := 0
	skippedCount := 0

	for _, toolDef := range tools {
		// Skip write tools if in read-only mode
		if readOnly && !toolDef.ReadOnly {
			log.Debug().
				Str("tool", toolDef.Name).
				Msg("Skipping tool (read-only mode enabled)")
			skippedCount++
			continue
		}

		// Build and register the tool
		tool := toolDef.BuildTool()
		mcpServer.AddTool(tool, toolDef.Handler)

		log.Debug().
			Str("tool", toolDef.Name).
			Bool("read_only", toolDef.ReadOnly).
			Msg("Tool registered")
		registeredCount++
	}

	log.Info().
		Int("registered", registeredCount).
		Int("skipped", skippedCount).
		Msg("Health tools registration complete")

	return nil
}

// getToolDefinitions returns all health tool definitions
func (h *HealthHandler) getToolDefinitions() []ToolDefinition {
	return []ToolDefinition{
		{
			Name:        "ceph_cluster_health",
			Description: "Get the current health status of the Ceph cluster",
			ReadOnly:    true,
			BuildTool: func() mcp.Tool {
				return mcp.NewTool("ceph_cluster_health",
					mcp.WithDescription("Get the current health status of the Ceph cluster. Returns the overall cluster health status (HEALTH_OK, HEALTH_WARN, or HEALTH_ERR) along with any health checks and a human-readable summary."),
				)
			},
			Handler: h.HandleClusterHealth,
		},
	}
}

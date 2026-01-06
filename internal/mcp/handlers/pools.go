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

// PoolsHandler handles pool-related MCP tool execution requests
type PoolsHandler struct {
	cephClient ceph.Client
}

// NewPoolsHandler creates a new pools handler
func NewPoolsHandler(cephClient ceph.Client) *PoolsHandler {
	return &PoolsHandler{
		cephClient: cephClient,
	}
}

// HandleListPools handles the ceph_list_pools tool
func (h *PoolsHandler) HandleListPools(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	log.Debug().Msg("Executing ceph_list_pools tool")

	pools, err := h.cephClient.ListPools(ctx)
	if err != nil {
		log.Error().Err(err).Msg("Failed to list pools")
		return mcp.NewToolResultError(fmt.Sprintf("Failed to list pools: %v", err)), nil
	}

	// Convert to JSON
	data, err := json.Marshal(pools)
	if err != nil {
		log.Error().Err(err).Msg("Failed to marshal pools")
		return mcp.NewToolResultError(fmt.Sprintf("Failed to marshal pools: %v", err)), nil
	}

	log.Debug().
		Int("count", len(pools)).
		Msg("Pools listed successfully")

	return mcp.NewToolResultText(string(data)), nil
}

// HandleGetPoolStats handles the ceph_get_pool_stats tool
func (h *PoolsHandler) HandleGetPoolStats(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	log.Debug().Msg("Executing ceph_get_pool_stats tool")

	// Extract pool_name parameter
	poolName := mcp.ParseString(request, "pool_name", "")
	if poolName == "" {
		return mcp.NewToolResultError("Missing or invalid 'pool_name' parameter"), nil
	}

	log.Debug().Str("pool_name", poolName).Msg("Getting pool stats")

	stats, err := h.cephClient.GetPoolStats(ctx, poolName)
	if err != nil {
		log.Error().
			Err(err).
			Str("pool_name", poolName).
			Msg("Failed to get pool stats")
		return mcp.NewToolResultError(fmt.Sprintf("Failed to get pool stats: %v", err)), nil
	}

	// Convert to JSON
	data, err := json.Marshal(stats)
	if err != nil {
		log.Error().Err(err).Msg("Failed to marshal pool stats")
		return mcp.NewToolResultError(fmt.Sprintf("Failed to marshal pool stats: %v", err)), nil
	}

	log.Debug().
		Str("pool_name", poolName).
		Msg("Pool stats retrieved successfully")

	return mcp.NewToolResultText(string(data)), nil
}

// RegisterTools registers all pool-related tools with the MCP server
func (h *PoolsHandler) RegisterTools(mcpServer *server.MCPServer, readOnly bool) error {
	log.Debug().
		Bool("read_only", readOnly).
		Msg("Registering pool tools")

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
		Msg("Pool tools registration complete")

	return nil
}

// getToolDefinitions returns all pool tool definitions
func (h *PoolsHandler) getToolDefinitions() []ToolDefinition {
	return []ToolDefinition{
		{
			Name:        "ceph_list_pools",
			Description: "List all storage pools in the Ceph cluster",
			ReadOnly:    true,
			BuildTool: func() mcp.Tool {
				return mcp.NewTool("ceph_list_pools",
					mcp.WithDescription("List all storage pools in the Ceph cluster. Returns an array of pool objects with details like ID, name, size, placement groups, and type."),
				)
			},
			Handler: h.HandleListPools,
		},
		{
			Name:        "ceph_get_pool_stats",
			Description: "Get statistics for a specific pool",
			ReadOnly:    true,
			BuildTool: func() mcp.Tool {
				return mcp.NewTool("ceph_get_pool_stats",
					mcp.WithDescription("Get detailed statistics for a specific storage pool. Returns usage information including bytes used, available space, object count, and I/O operations."),
					mcp.WithString("pool_name",
						mcp.Required(),
						mcp.Description("Name of the pool to get statistics for"),
					),
				)
			},
			Handler: h.HandleGetPoolStats,
		},
	}
}

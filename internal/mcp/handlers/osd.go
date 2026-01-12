package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/jneo8/ceph-mcp-server/internal/ceph"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/rs/zerolog/log"
)

// OSDHandler handles OSD-related MCP tool execution requests
type OSDHandler struct {
	cephClient ceph.Client
}

// NewOSDHandler creates a new OSD handler
func NewOSDHandler(cephClient ceph.Client) *OSDHandler {
	return &OSDHandler{
		cephClient: cephClient,
	}
}

// HandleGetOSDTree handles the ceph_get_osd_tree tool
func (h *OSDHandler) HandleGetOSDTree(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	log.Debug().Msg("Executing ceph_get_osd_tree tool")

	tree, err := h.cephClient.GetOSDTree(ctx)
	if err != nil {
		log.Error().Err(err).Msg("Failed to get OSD tree")
		return mcp.NewToolResultError(fmt.Sprintf("Failed to get OSD tree: %v", err)), nil
	}

	// Convert to JSON
	data, err := json.Marshal(tree)
	if err != nil {
		log.Error().Err(err).Msg("Failed to marshal OSD tree")
		return mcp.NewToolResultError(fmt.Sprintf("Failed to marshal OSD tree: %v", err)), nil
	}

	log.Debug().
		Int("nodes_count", len(tree.Nodes)).
		Msg("OSD tree retrieved successfully")

	return mcp.NewToolResultText(string(data)), nil
}

// HandleGetOSDInfo handles the ceph_get_osd_info tool
func (h *OSDHandler) HandleGetOSDInfo(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	log.Debug().Msg("Executing ceph_get_osd_info tool")

	// Extract osd_id parameter
	osdIDStr := mcp.ParseString(request, "osd_id", "")
	if osdIDStr == "" {
		return mcp.NewToolResultError("Missing or invalid 'osd_id' parameter"), nil
	}

	osdID, err := strconv.Atoi(osdIDStr)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Invalid 'osd_id' parameter: must be a number: %v", err)), nil
	}

	log.Debug().Int("osd_id", osdID).Msg("Getting OSD info")

	osdInfo, err := h.cephClient.GetOSDInfo(ctx, osdID)
	if err != nil {
		log.Error().
			Err(err).
			Int("osd_id", osdID).
			Msg("Failed to get OSD info")
		return mcp.NewToolResultError(fmt.Sprintf("Failed to get OSD info: %v", err)), nil
	}

	// Convert to JSON
	data, err := json.Marshal(osdInfo)
	if err != nil {
		log.Error().Err(err).Msg("Failed to marshal OSD info")
		return mcp.NewToolResultError(fmt.Sprintf("Failed to marshal OSD info: %v", err)), nil
	}

	log.Debug().
		Int("osd_id", osdID).
		Msg("OSD info retrieved successfully")

	return mcp.NewToolResultText(string(data)), nil
}

// HandleGetPGSummary handles the ceph_get_pg_summary tool
func (h *OSDHandler) HandleGetPGSummary(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	log.Debug().Msg("Executing ceph_get_pg_summary tool")

	pgSummary, err := h.cephClient.GetPGSummary(ctx)
	if err != nil {
		log.Error().Err(err).Msg("Failed to get PG summary")
		return mcp.NewToolResultError(fmt.Sprintf("Failed to get PG summary: %v", err)), nil
	}

	// Convert to JSON
	data, err := json.Marshal(pgSummary)
	if err != nil {
		log.Error().Err(err).Msg("Failed to marshal PG summary")
		return mcp.NewToolResultError(fmt.Sprintf("Failed to marshal PG summary: %v", err)), nil
	}

	log.Debug().
		Int("num_pgs", pgSummary.NumPGs).
		Msg("PG summary retrieved successfully")

	return mcp.NewToolResultText(string(data)), nil
}

// RegisterTools registers all OSD-related tools with the MCP server
func (h *OSDHandler) RegisterTools(mcpServer *server.MCPServer, readOnly bool) error {
	log.Debug().
		Bool("read_only", readOnly).
		Msg("Registering OSD tools")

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
		Msg("OSD tools registration complete")

	return nil
}

// getToolDefinitions returns all OSD tool definitions
func (h *OSDHandler) getToolDefinitions() []ToolDefinition {
	return []ToolDefinition{
		{
			Name:        "ceph_get_osd_tree",
			Description: "Get the OSD tree showing hierarchy and status",
			ReadOnly:    true,
			BuildTool: func() mcp.Tool {
				return mcp.NewTool("ceph_get_osd_tree",
					mcp.WithDescription("Get the hierarchical OSD tree showing the CRUSH map structure, including hosts, racks, and individual OSDs with their up/down and in/out status. This is useful for understanding the physical topology and identifying which OSDs are having issues."),
				)
			},
			Handler: h.HandleGetOSDTree,
		},
		{
			Name:        "ceph_get_osd_info",
			Description: "Get detailed information about a specific OSD",
			ReadOnly:    true,
			BuildTool: func() mcp.Tool {
				return mcp.NewTool("ceph_get_osd_info",
					mcp.WithDescription("Get detailed information about a specific OSD including its UUID, up/down status, in/out status, weight, addresses, and state. Use this to diagnose issues with individual OSDs."),
					mcp.WithString("osd_id",
						mcp.Required(),
						mcp.Description("The OSD ID to get information about (e.g., 0, 1, 2)"),
					),
				)
			},
			Handler: h.HandleGetOSDInfo,
		},
		{
			Name:        "ceph_get_pg_summary",
			Description: "Get placement group status summary",
			ReadOnly:    true,
			BuildTool: func() mcp.Tool {
				return mcp.NewTool("ceph_get_pg_summary",
					mcp.WithDescription("Get a summary of placement group (PG) status across the cluster. Shows the number of PGs, their states (active, clean, degraded, peered, etc.), and overall cluster data distribution. Critical for diagnosing data availability and consistency issues."),
				)
			},
			Handler: h.HandleGetPGSummary,
		},
	}
}

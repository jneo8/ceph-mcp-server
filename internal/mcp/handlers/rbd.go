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

// RBDHandler handles RBD-related MCP tool execution requests
type RBDHandler struct {
	cephClient ceph.Client
}

// NewRBDHandler creates a new RBD handler
func NewRBDHandler(cephClient ceph.Client) *RBDHandler {
	return &RBDHandler{
		cephClient: cephClient,
	}
}

// HandleListRBDImages handles the ceph_list_rbd_images tool
func (h *RBDHandler) HandleListRBDImages(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	log.Debug().Msg("Executing ceph_list_rbd_images tool")

	// Extract pool_name parameter
	poolName := mcp.ParseString(request, "pool_name", "")
	if poolName == "" {
		return mcp.NewToolResultError("Missing or invalid 'pool_name' parameter"), nil
	}

	log.Debug().Str("pool_name", poolName).Msg("Listing RBD images")

	images, err := h.cephClient.ListRBDImages(ctx, poolName)
	if err != nil {
		log.Error().
			Err(err).
			Str("pool_name", poolName).
			Msg("Failed to list RBD images")
		return mcp.NewToolResultError(fmt.Sprintf("Failed to list RBD images: %v", err)), nil
	}

	// Convert to JSON
	data, err := json.Marshal(images)
	if err != nil {
		log.Error().Err(err).Msg("Failed to marshal RBD images")
		return mcp.NewToolResultError(fmt.Sprintf("Failed to marshal RBD images: %v", err)), nil
	}

	log.Debug().
		Str("pool_name", poolName).
		Int("count", len(images)).
		Msg("RBD images listed successfully")

	return mcp.NewToolResultText(string(data)), nil
}

// HandleGetRBDImageInfo handles the ceph_get_rbd_image_info tool
func (h *RBDHandler) HandleGetRBDImageInfo(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	log.Debug().Msg("Executing ceph_get_rbd_image_info tool")

	// Extract parameters
	poolName := mcp.ParseString(request, "pool_name", "")
	if poolName == "" {
		return mcp.NewToolResultError("Missing or invalid 'pool_name' parameter"), nil
	}

	imageName := mcp.ParseString(request, "image_name", "")
	if imageName == "" {
		return mcp.NewToolResultError("Missing or invalid 'image_name' parameter"), nil
	}

	log.Debug().
		Str("pool_name", poolName).
		Str("image_name", imageName).
		Msg("Getting RBD image info")

	image, err := h.cephClient.GetRBDImageInfo(ctx, poolName, imageName)
	if err != nil {
		log.Error().
			Err(err).
			Str("pool_name", poolName).
			Str("image_name", imageName).
			Msg("Failed to get RBD image info")
		return mcp.NewToolResultError(fmt.Sprintf("Failed to get RBD image info: %v", err)), nil
	}

	// Convert to JSON
	data, err := json.Marshal(image)
	if err != nil {
		log.Error().Err(err).Msg("Failed to marshal RBD image info")
		return mcp.NewToolResultError(fmt.Sprintf("Failed to marshal RBD image info: %v", err)), nil
	}

	log.Debug().
		Str("pool_name", poolName).
		Str("image_name", imageName).
		Msg("RBD image info retrieved successfully")

	return mcp.NewToolResultText(string(data)), nil
}

// RegisterTools registers all RBD-related tools with the MCP server
func (h *RBDHandler) RegisterTools(mcpServer *server.MCPServer, readOnly bool) error {
	log.Debug().
		Bool("read_only", readOnly).
		Msg("Registering RBD tools")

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
		Msg("RBD tools registration complete")

	return nil
}

// getToolDefinitions returns all RBD tool definitions
func (h *RBDHandler) getToolDefinitions() []ToolDefinition {
	return []ToolDefinition{
		{
			Name:        "ceph_list_rbd_images",
			Description: "List all RBD images in a pool",
			ReadOnly:    true,
			BuildTool: func() mcp.Tool {
				return mcp.NewTool("ceph_list_rbd_images",
					mcp.WithDescription("List all RADOS Block Device (RBD) images in a specified pool. Returns an array of RBD image objects with details like name, size, format, and features."),
					mcp.WithString("pool_name",
						mcp.Required(),
						mcp.Description("Name of the pool to list RBD images from"),
					),
				)
			},
			Handler: h.HandleListRBDImages,
		},
		{
			Name:        "ceph_get_rbd_image_info",
			Description: "Get detailed information about a specific RBD image",
			ReadOnly:    true,
			BuildTool: func() mcp.Tool {
				return mcp.NewTool("ceph_get_rbd_image_info",
					mcp.WithDescription("Get detailed information about a specific RADOS Block Device (RBD) image. Returns comprehensive metadata including size, object count, format, features, and snapshots."),
					mcp.WithString("pool_name",
						mcp.Required(),
						mcp.Description("Name of the pool containing the RBD image"),
					),
					mcp.WithString("image_name",
						mcp.Required(),
						mcp.Description("Name of the RBD image"),
					),
				)
			},
			Handler: h.HandleGetRBDImageInfo,
		},
	}
}

package ceph

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/ceph/go-ceph/rados"
	"github.com/ceph/go-ceph/rbd"
	"github.com/jneo8/ceph-mcp-server/internal/config"
	"github.com/rs/zerolog/log"
)

// Client defines the interface for Ceph cluster operations
type Client interface {
	// Connect establishes connection to the Ceph cluster
	Connect(ctx context.Context) error

	// Disconnect closes the connection to the Ceph cluster
	Disconnect() error

	// GetClusterHealth returns the current cluster health status
	GetClusterHealth(ctx context.Context) (*ClusterHealth, error)

	// Pool operations
	ListPools(ctx context.Context) ([]Pool, error)
	GetPoolStats(ctx context.Context, poolName string) (*PoolStats, error)
	CreatePool(ctx context.Context, poolName string, pgNum int) error
	DeletePool(ctx context.Context, poolName string) error

	// RBD operations
	ListRBDImages(ctx context.Context, poolName string) ([]RBDImage, error)
	GetRBDImageInfo(ctx context.Context, poolName, imageName string) (*RBDImage, error)
	CreateRBDImage(ctx context.Context, poolName, imageName string, size uint64) error
	DeleteRBDImage(ctx context.Context, poolName, imageName string) error

	// OSD operations
	GetOSDTree(ctx context.Context) (*OSDTree, error)
	GetOSDInfo(ctx context.Context, osdID int) (*OSDInfo, error)
	GetPGSummary(ctx context.Context) (*PGSummary, error)
}

// client is the concrete implementation of the Client interface
type client struct {
	cfg  *config.CephConfig
	conn *rados.Conn
}

// NewClient creates a new Ceph client
func NewClient(cfg *config.CephConfig) Client {
	return &client{
		cfg: cfg,
	}
}

// Connect establishes connection to the Ceph cluster
func (c *client) Connect(ctx context.Context) error {
	log.Info().Msg("Connecting to Ceph cluster...")

	// Create a new connection with client ID
	conn, err := rados.NewConnWithUser(c.cfg.ClientID)
	if err != nil {
		return fmt.Errorf("creating RADOS connection: %w", err)
	}

	// Set monitor addresses
	if len(c.cfg.Monitors) > 0 {
		monAddrs := strings.Join(c.cfg.Monitors, ",")
		if err := conn.SetConfigOption("mon_host", monAddrs); err != nil {
			conn.Shutdown()
			return fmt.Errorf("setting monitor addresses: %w", err)
		}
		log.Info().Str("monitors", monAddrs).Msg("Using monitor addresses")
	}

	// Set authentication key if provided
	if c.cfg.Key != "" {
		if err := conn.SetConfigOption("key", c.cfg.Key); err != nil {
			conn.Shutdown()
			return fmt.Errorf("setting authentication key: %w", err)
		}
		log.Info().Msg("Authentication key configured")
	}

	// Connect to the cluster
	if err := conn.Connect(); err != nil {
		conn.Shutdown()
		return fmt.Errorf("connecting to cluster: %w", err)
	}

	c.conn = conn
	log.Info().Msg("Successfully connected to Ceph cluster")
	return nil
}

// Disconnect closes the connection to the Ceph cluster
func (c *client) Disconnect() error {
	if c.conn != nil {
		c.conn.Shutdown()
		log.Info().Msg("Disconnected from Ceph cluster")
	}
	return nil
}

// GetClusterHealth returns the current cluster health status
func (c *client) GetClusterHealth(ctx context.Context) (*ClusterHealth, error) {
	if c.conn == nil {
		return nil, fmt.Errorf("not connected to Ceph cluster")
	}

	// Execute 'ceph health' command
	cmd := []byte(`{"prefix": "health", "format": "json"}`)
	buf, _, err := c.conn.MonCommand(cmd)
	if err != nil {
		return nil, fmt.Errorf("executing health command: %w", err)
	}

	// Parse the JSON response
	var healthData struct {
		Status string `json:"status"`
		Checks map[string]struct {
			Severity string `json:"severity"`
			Summary  struct {
				Message string `json:"message"`
			} `json:"summary"`
		} `json:"checks"`
		Summary []struct {
			Severity string `json:"severity"`
			Summary  string `json:"summary"`
		} `json:"summary"`
	}

	if err := json.Unmarshal(buf, &healthData); err != nil {
		return nil, fmt.Errorf("parsing health response: %w", err)
	}

	// Convert checks to simpler format
	checks := make(map[string]string)
	for name, check := range healthData.Checks {
		checks[name] = check.Summary.Message
	}

	// Build summary from summary array
	var summaryParts []string
	for _, s := range healthData.Summary {
		summaryParts = append(summaryParts, s.Summary)
	}
	summary := strings.Join(summaryParts, "; ")
	if summary == "" {
		summary = "Cluster is healthy"
	}

	return &ClusterHealth{
		Status:  healthData.Status,
		Checks:  checks,
		Summary: summary,
	}, nil
}

// ListPools returns all pools in the cluster
func (c *client) ListPools(ctx context.Context) ([]Pool, error) {
	if c.conn == nil {
		return nil, fmt.Errorf("not connected to Ceph cluster")
	}

	// Get list of pool names and details
	cmd := []byte(`{"prefix": "osd pool ls", "detail": "detail", "format": "json"}`)
	buf, _, err := c.conn.MonCommand(cmd)
	if err != nil {
		return nil, fmt.Errorf("executing pool ls command: %w", err)
	}

	// Parse the response
	var poolsData []struct {
		PoolID   int64  `json:"pool"`
		PoolName string `json:"pool_name"`
		Size     int    `json:"size"`
		MinSize  int    `json:"min_size"`
		PgNum    int    `json:"pg_num"`
		PgpNum   int    `json:"pgp_num"`
		Type     int    `json:"type"` // 1 = replicated, 3 = erasure
		CrushRule int   `json:"crush_rule"`
	}

	if err := json.Unmarshal(buf, &poolsData); err != nil {
		return nil, fmt.Errorf("parsing pool ls response: %w", err)
	}

	// Convert to our Pool type
	pools := make([]Pool, 0, len(poolsData))
	for _, p := range poolsData {
		poolType := "replicated"
		if p.Type == 3 {
			poolType = "erasure"
		}

		pools = append(pools, Pool{
			ID:           p.PoolID,
			Name:         p.PoolName,
			Size:         p.Size,
			MinSize:      p.MinSize,
			PgNum:        p.PgNum,
			PgpNum:       p.PgpNum,
			Type:         poolType,
			CrushRuleset: p.CrushRule,
		})
	}

	return pools, nil
}

// GetPoolStats returns statistics for a specific pool
func (c *client) GetPoolStats(ctx context.Context, poolName string) (*PoolStats, error) {
	if c.conn == nil {
		return nil, fmt.Errorf("not connected to Ceph cluster")
	}

	// Get pool statistics using df command
	cmd := []byte(`{"prefix": "df", "format": "json"}`)
	buf, _, err := c.conn.MonCommand(cmd)
	if err != nil {
		return nil, fmt.Errorf("executing df command: %w", err)
	}

	// Parse the response
	var dfData struct {
		Pools []struct {
			Name  string `json:"name"`
			ID    int64  `json:"id"`
			Stats struct {
				BytesUsed   uint64  `json:"bytes_used"`
				MaxAvail    uint64  `json:"max_avail"`
				Objects     uint64  `json:"objects"`
				PercentUsed float64 `json:"percent_used"`
			} `json:"stats"`
		} `json:"pools"`
	}

	if err := json.Unmarshal(buf, &dfData); err != nil {
		return nil, fmt.Errorf("parsing df response: %w", err)
	}

	// Find the requested pool
	for _, pool := range dfData.Pools {
		if pool.Name == poolName {
			return &PoolStats{
				PoolName:    poolName,
				BytesUsed:   pool.Stats.BytesUsed,
				MaxAvail:    pool.Stats.MaxAvail,
				Objects:     pool.Stats.Objects,
				PercentUsed: pool.Stats.PercentUsed,
				// Note: Read/Write ops and bytes would require pool stats from perf counters
				// which is more complex. Setting to 0 for now.
				ReadOps:    0,
				ReadBytes:  0,
				WriteOps:   0,
				WriteBytes: 0,
			}, nil
		}
	}

	return nil, fmt.Errorf("pool not found: %s", poolName)
}

// CreatePool creates a new pool
func (c *client) CreatePool(ctx context.Context, poolName string, pgNum int) error {
	if c.conn == nil {
		return fmt.Errorf("not connected to Ceph cluster")
	}

	// Create a replicated pool
	cmd := []byte(fmt.Sprintf(`{"prefix": "osd pool create", "pool": "%s", "pg_num": %d, "pool_type": "replicated"}`, poolName, pgNum))
	_, _, err := c.conn.MonCommand(cmd)
	if err != nil {
		return fmt.Errorf("creating pool: %w", err)
	}

	log.Info().Str("pool", poolName).Int("pg_num", pgNum).Msg("Created pool")
	return nil
}

// DeletePool deletes a pool
func (c *client) DeletePool(ctx context.Context, poolName string) error {
	if c.conn == nil {
		return fmt.Errorf("not connected to Ceph cluster")
	}

	// Delete pool (requires confirmation)
	cmd := []byte(fmt.Sprintf(`{"prefix": "osd pool delete", "pool": "%s", "pool2": "%s", "yes_i_really_really_mean_it": true}`, poolName, poolName))
	_, _, err := c.conn.MonCommand(cmd)
	if err != nil {
		return fmt.Errorf("deleting pool: %w", err)
	}

	log.Info().Str("pool", poolName).Msg("Deleted pool")
	return nil
}

// ListRBDImages returns all RBD images in a pool
func (c *client) ListRBDImages(ctx context.Context, poolName string) ([]RBDImage, error) {
	if c.conn == nil {
		return nil, fmt.Errorf("not connected to Ceph cluster")
	}

	// Open IOContext for the pool
	ioctx, err := c.conn.OpenIOContext(poolName)
	if err != nil {
		return nil, fmt.Errorf("opening IO context for pool %s: %w", poolName, err)
	}
	defer ioctx.Destroy()

	// Get list of RBD image names
	imageNames, err := rbd.GetImageNames(ioctx)
	if err != nil {
		return nil, fmt.Errorf("listing RBD images: %w", err)
	}

	// Get details for each image
	images := make([]RBDImage, 0, len(imageNames))
	for _, name := range imageNames {
		// Open the image (read-only)
		img, err := rbd.OpenImageReadOnly(ioctx, name, rbd.NoSnapshot)
		if err != nil {
			log.Warn().Err(err).Str("image", name).Msg("Failed to open image, skipping")
			continue
		}

		// Get image info
		info, err := c.getRBDImageDetails(img, poolName, name)
		if closeErr := img.Close(); closeErr != nil {
			log.Warn().Err(closeErr).Str("image", name).Msg("Failed to close image")
		}

		if err != nil {
			log.Warn().Err(err).Str("image", name).Msg("Failed to get image details, skipping")
			continue
		}

		images = append(images, *info)
	}

	return images, nil
}

// getRBDImageDetails is a helper function to extract details from an opened RBD image
func (c *client) getRBDImageDetails(img *rbd.Image, poolName, imageName string) (*RBDImage, error) {
	// Get image size
	size, err := img.GetSize()
	if err != nil {
		return nil, fmt.Errorf("getting image size: %w", err)
	}

	// Get image stat info
	stat, err := img.Stat()
	if err != nil {
		return nil, fmt.Errorf("getting image stat: %w", err)
	}

	// Get image features
	features, err := img.GetFeatures()
	if err != nil {
		// Some versions might not support this, default to empty
		features = 0
	}

	// Convert feature flags to strings
	featureStrings := make([]string, 0)
	featureMap := map[uint64]string{
		1:   "layering",
		2:   "striping",
		4:   "exclusive-lock",
		8:   "object-map",
		16:  "fast-diff",
		32:  "deep-flatten",
		64:  "journaling",
		128: "data-pool",
	}
	for flag, name := range featureMap {
		if features&flag != 0 {
			featureStrings = append(featureStrings, name)
		}
	}

	// Get snapshots
	snapNames, err := img.GetSnapshotNames()
	if err != nil {
		snapNames = []rbd.SnapInfo{} // Default to empty if error
	}

	snapshots := make([]RBDSnapshot, 0, len(snapNames))
	for _, snap := range snapNames {
		snapshots = append(snapshots, RBDSnapshot{
			Name:      snap.Name,
			Size:      snap.Size,
			Protected: false, // Would need to check protection status separately
		})
	}

	return &RBDImage{
		Name:      imageName,
		Pool:      poolName,
		Size:      size,
		Objects:   stat.Num_objs,
		Order:     stat.Order,
		Format:    2, // Assuming format 2 for modern images
		Features:  featureStrings,
		Snapshots: snapshots,
	}, nil
}

// GetRBDImageInfo returns detailed information about an RBD image
func (c *client) GetRBDImageInfo(ctx context.Context, poolName, imageName string) (*RBDImage, error) {
	if c.conn == nil {
		return nil, fmt.Errorf("not connected to Ceph cluster")
	}

	// Open IOContext for the pool
	ioctx, err := c.conn.OpenIOContext(poolName)
	if err != nil {
		return nil, fmt.Errorf("opening IO context for pool %s: %w", poolName, err)
	}
	defer ioctx.Destroy()

	// Open the image (read-only)
	img, err := rbd.OpenImageReadOnly(ioctx, imageName, rbd.NoSnapshot)
	if err != nil {
		return nil, fmt.Errorf("opening image %s: %w", imageName, err)
	}
	defer func() {
		if err := img.Close(); err != nil {
			log.Warn().Err(err).Str("image", imageName).Msg("Failed to close image")
		}
	}()

	// Get image details
	return c.getRBDImageDetails(img, poolName, imageName)
}

// CreateRBDImage creates a new RBD image
func (c *client) CreateRBDImage(ctx context.Context, poolName, imageName string, size uint64) error {
	if c.conn == nil {
		return fmt.Errorf("not connected to Ceph cluster")
	}

	// Open IOContext for the pool
	ioctx, err := c.conn.OpenIOContext(poolName)
	if err != nil {
		return fmt.Errorf("opening IO context for pool %s: %w", poolName, err)
	}
	defer ioctx.Destroy()

	// Create the RBD image with default features
	_, err = rbd.Create(ioctx, imageName, size, 22) // 22 = 4MB object size (2^22 bytes)
	if err != nil {
		return fmt.Errorf("creating RBD image: %w", err)
	}

	log.Info().
		Str("pool", poolName).
		Str("image", imageName).
		Uint64("size", size).
		Msg("Created RBD image")

	return nil
}

// DeleteRBDImage deletes an RBD image
func (c *client) DeleteRBDImage(ctx context.Context, poolName, imageName string) error {
	if c.conn == nil {
		return fmt.Errorf("not connected to Ceph cluster")
	}

	// Open IOContext for the pool
	ioctx, err := c.conn.OpenIOContext(poolName)
	if err != nil {
		return fmt.Errorf("opening IO context for pool %s: %w", poolName, err)
	}
	defer ioctx.Destroy()

	// Delete the RBD image
	err = rbd.RemoveImage(ioctx, imageName)
	if err != nil {
		return fmt.Errorf("deleting RBD image: %w", err)
	}

	log.Info().
		Str("pool", poolName).
		Str("image", imageName).
		Msg("Deleted RBD image")

	return nil
}

// GetOSDTree returns the OSD tree showing hierarchy and status
func (c *client) GetOSDTree(ctx context.Context) (*OSDTree, error) {
	if c.conn == nil {
		return nil, fmt.Errorf("not connected to Ceph cluster")
	}

	// Execute 'osd tree' command
	cmd := []byte(`{"prefix": "osd tree", "format": "json"}`)
	buf, _, err := c.conn.MonCommand(cmd)
	if err != nil {
		return nil, fmt.Errorf("executing osd tree command: %w", err)
	}

	// Parse the JSON response
	var treeData struct {
		Nodes []struct {
			ID          int                `json:"id"`
			Name        string             `json:"name"`
			Type        string             `json:"type"`
			TypeID      int                `json:"type_id"`
			CrushWeight float64            `json:"crush_weight,omitempty"`
			Depth       int                `json:"depth"`
			PoolWeights map[string]float64 `json:"pool_weights,omitempty"`
			Reweight    float64            `json:"reweight,omitempty"`
			Status      string             `json:"status,omitempty"`
			DeviceClass string             `json:"device_class,omitempty"`
			Children    []int              `json:"children,omitempty"`
		} `json:"nodes"`
		Stray []struct {
			ID          int                `json:"id"`
			Name        string             `json:"name"`
			Type        string             `json:"type"`
			TypeID      int                `json:"type_id"`
			CrushWeight float64            `json:"crush_weight,omitempty"`
			Depth       int                `json:"depth"`
			PoolWeights map[string]float64 `json:"pool_weights,omitempty"`
			Reweight    float64            `json:"reweight,omitempty"`
			Status      string             `json:"status,omitempty"`
			DeviceClass string             `json:"device_class,omitempty"`
			Children    []int              `json:"children,omitempty"`
		} `json:"stray,omitempty"`
	}

	if err := json.Unmarshal(buf, &treeData); err != nil {
		return nil, fmt.Errorf("parsing osd tree response: %w", err)
	}

	// Convert to our OSDTree type
	tree := &OSDTree{
		Nodes: make([]OSDTreeNode, len(treeData.Nodes)),
		Stray: make([]OSDTreeNode, len(treeData.Stray)),
	}

	for i, node := range treeData.Nodes {
		tree.Nodes[i] = OSDTreeNode{
			ID:          node.ID,
			Name:        node.Name,
			Type:        node.Type,
			TypeID:      node.TypeID,
			CrushWeight: node.CrushWeight,
			Depth:       node.Depth,
			PoolWeights: node.PoolWeights,
			Reweight:    node.Reweight,
			Status:      node.Status,
			Class:       node.DeviceClass,
			Children:    node.Children,
		}
	}

	for i, node := range treeData.Stray {
		tree.Stray[i] = OSDTreeNode{
			ID:          node.ID,
			Name:        node.Name,
			Type:        node.Type,
			TypeID:      node.TypeID,
			CrushWeight: node.CrushWeight,
			Depth:       node.Depth,
			PoolWeights: node.PoolWeights,
			Reweight:    node.Reweight,
			Status:      node.Status,
			Class:       node.DeviceClass,
			Children:    node.Children,
		}
	}

	return tree, nil
}

// GetOSDInfo returns detailed information about a specific OSD
func (c *client) GetOSDInfo(ctx context.Context, osdID int) (*OSDInfo, error) {
	if c.conn == nil {
		return nil, fmt.Errorf("not connected to Ceph cluster")
	}

	// Execute 'osd dump' command to get OSD details
	cmd := []byte(`{"prefix": "osd dump", "format": "json"}`)
	buf, _, err := c.conn.MonCommand(cmd)
	if err != nil {
		return nil, fmt.Errorf("executing osd dump command: %w", err)
	}

	// Parse the JSON response
	var dumpData struct {
		OSDs []struct {
			OSD             int      `json:"osd"`
			UUID            string   `json:"uuid"`
			Up              int      `json:"up"`
			In              int      `json:"in"`
			Weight          float64  `json:"weight"`
			PrimaryAffinity float64  `json:"primary_affinity"`
			State           []string `json:"state"`
			PublicAddr      string   `json:"public_addr"`
			ClusterAddr     string   `json:"cluster_addr"`
		} `json:"osds"`
	}

	if err := json.Unmarshal(buf, &dumpData); err != nil {
		return nil, fmt.Errorf("parsing osd dump response: %w", err)
	}

	// Find the requested OSD
	for _, osd := range dumpData.OSDs {
		if osd.OSD == osdID {
			return &OSDInfo{
				ID:              osd.OSD,
				UUID:            osd.UUID,
				Up:              osd.Up == 1,
				In:              osd.In == 1,
				Weight:          osd.Weight,
				PrimaryAffinity: osd.PrimaryAffinity,
				State:           osd.State,
				PublicAddr:      osd.PublicAddr,
				ClusterAddr:     osd.ClusterAddr,
			}, nil
		}
	}

	return nil, fmt.Errorf("OSD %d not found", osdID)
}

// GetPGSummary returns a summary of placement group status
func (c *client) GetPGSummary(ctx context.Context) (*PGSummary, error) {
	if c.conn == nil {
		return nil, fmt.Errorf("not connected to Ceph cluster")
	}

	// Execute 'pg stat' command
	cmd := []byte(`{"prefix": "pg stat", "format": "json"}`)
	buf, _, err := c.conn.MonCommand(cmd)
	if err != nil {
		return nil, fmt.Errorf("executing pg stat command: %w", err)
	}

	// Parse the JSON response
	var pgStatData struct {
		NumPGs           int    `json:"num_pgs"`
		NumPools         int    `json:"num_pools"`
		NumObjects       uint64 `json:"num_objects"`
		DataBytes        uint64 `json:"data_bytes"`
		BytesUsed        uint64 `json:"bytes_used"`
		BytesAvail       uint64 `json:"bytes_avail"`
		BytesTotal       uint64 `json:"bytes_total"`
		PGsByState       []struct {
			StateName string `json:"state_name"`
			Count     int    `json:"count"`
		} `json:"pgs_by_state"`
	}

	if err := json.Unmarshal(buf, &pgStatData); err != nil {
		return nil, fmt.Errorf("parsing pg stat response: %w", err)
	}

	// Convert PG states
	states := make([]PGState, len(pgStatData.PGsByState))
	for i, state := range pgStatData.PGsByState {
		states[i] = PGState{
			StateName: state.StateName,
			Count:     state.Count,
		}
	}

	return &PGSummary{
		NumPGs:       pgStatData.NumPGs,
		NumPools:     pgStatData.NumPools,
		NumObjects:   pgStatData.NumObjects,
		DataBytes:    pgStatData.DataBytes,
		BytesUsed:    pgStatData.BytesUsed,
		BytesAvail:   pgStatData.BytesAvail,
		BytesTotal:   pgStatData.BytesTotal,
		StatesByName: states,
	}, nil
}

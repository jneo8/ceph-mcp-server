package ceph

// ClusterHealth represents the overall health status of a Ceph cluster
type ClusterHealth struct {
	Status  string            `json:"status"`  // HEALTH_OK, HEALTH_WARN, HEALTH_ERR
	Checks  map[string]string `json:"checks"`  // Health check details
	Summary string            `json:"summary"` // Human-readable summary
}

// Pool represents a Ceph storage pool
type Pool struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	Size         int    `json:"size"`          // Replication size
	MinSize      int    `json:"min_size"`      // Minimum replication size
	PgNum        int    `json:"pg_num"`        // Number of placement groups
	PgpNum       int    `json:"pgp_num"`       // Number of placement groups for placement
	Type         string `json:"type"`          // replicated or erasure
	CrushRuleset int    `json:"crush_ruleset"` // CRUSH ruleset ID
}

// PoolStats represents statistics for a pool
type PoolStats struct {
	PoolName    string  `json:"pool_name"`
	BytesUsed   uint64  `json:"bytes_used"`
	MaxAvail    uint64  `json:"max_avail"`
	Objects     uint64  `json:"objects"`
	ReadOps     uint64  `json:"read_ops"`
	ReadBytes   uint64  `json:"read_bytes"`
	WriteOps    uint64  `json:"write_ops"`
	WriteBytes  uint64  `json:"write_bytes"`
	PercentUsed float64 `json:"percent_used"`
}

// RBDImage represents an RBD (RADOS Block Device) image
type RBDImage struct {
	Name      string        `json:"name"`
	Pool      string        `json:"pool"`
	Size      uint64        `json:"size"`      // Size in bytes
	Objects   uint64        `json:"objects"`   // Number of objects
	Order     int           `json:"order"`     // Object size order (2^order bytes)
	Format    int           `json:"format"`    // Image format (1 or 2)
	Features  []string      `json:"features"`  // RBD features enabled
	Snapshots []RBDSnapshot `json:"snapshots"` // Snapshots of this image
}

// RBDSnapshot represents a snapshot of an RBD image
type RBDSnapshot struct {
	Name      string `json:"name"`
	Size      uint64 `json:"size"`
	Protected bool   `json:"protected"`
}

// OSDInfo represents information about an OSD
type OSDInfo struct {
	ID       int     `json:"id"`
	UUID     string  `json:"uuid"`
	Up       bool    `json:"up"`
	In       bool    `json:"in"`
	Weight   float64 `json:"weight"`
	PrimaryAffinity float64 `json:"primary_affinity"`
	State    []string `json:"state"`
	PublicAddr string `json:"public_addr"`
	ClusterAddr string `json:"cluster_addr"`
}

// OSDTreeNode represents a node in the OSD tree (host, rack, root, or OSD)
type OSDTreeNode struct {
	ID       int      `json:"id"`
	Name     string   `json:"name"`
	Type     string   `json:"type"` // root, host, osd, etc.
	TypeID   int      `json:"type_id"`
	CrushWeight float64 `json:"crush_weight,omitempty"`
	Depth    int      `json:"depth"`
	PoolWeights map[string]float64 `json:"pool_weights,omitempty"`
	Reweight float64  `json:"reweight,omitempty"`
	Status   string   `json:"status,omitempty"` // up, down
	Class    string   `json:"device_class,omitempty"` // hdd, ssd, nvme
	Children []int    `json:"children,omitempty"`
}

// OSDTree represents the hierarchical OSD tree structure
type OSDTree struct {
	Nodes []OSDTreeNode `json:"nodes"`
	Stray []OSDTreeNode `json:"stray"`
}

// PGState represents the state of placement groups
type PGState struct {
	StateName string `json:"state_name"`
	Count     int    `json:"count"`
}

// PGSummary represents a summary of placement group status
type PGSummary struct {
	NumPGs           int       `json:"num_pgs"`
	NumPools         int       `json:"num_pools"`
	NumObjects       uint64    `json:"num_objects"`
	DataBytes        uint64    `json:"data_bytes"`
	BytesUsed        uint64    `json:"bytes_used"`
	BytesAvail       uint64    `json:"bytes_avail"`
	BytesTotal       uint64    `json:"bytes_total"`
	StatesByName     []PGState `json:"states_by_name"`
}

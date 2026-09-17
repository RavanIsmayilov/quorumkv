package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const MetadataSchemaVersion uint32 = 1

type NodeMetadata struct {
	SchemaVersion   uint32 `json:"schema_version"`
	NodeID          string `json:"node_id"`
	ClusterID       string `json:"cluster_id"`
	CreatedUnixNano int64  `json:"created_unix_nano"`
}

func metadataPath(dataDir string) string {
	return filepath.Join(dataDir, "node-metadata.json")
}

func WriteMetadataAtomic(dataDir string, meta *NodeMetadata) error {
	if meta.SchemaVersion == 0 {
		meta.SchemaVersion = MetadataSchemaVersion
	}
	data, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return fmt.Errorf("storage: marshal metadata: %w", err)
	}
	final := metadataPath(dataDir)
	tmp := final + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return fmt.Errorf("storage: write temp metadata: %w", err)
	}
	if err := os.Rename(tmp, final); err != nil {
		return fmt.Errorf("storage: rename metadata: %w", err)
	}
	dir, err := os.Open(dataDir)
	if err == nil {
		_ = dir.Sync()
		_ = dir.Close()
	}
	return nil
}

func ReadMetadata(dataDir string) (*NodeMetadata, error) {
	data, err := os.ReadFile(metadataPath(dataDir))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ErrNotInitialized
		}
		return nil, fmt.Errorf("storage: read metadata: %w", err)
	}
	var meta NodeMetadata
	if err := json.Unmarshal(data, &meta); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrCorrupt, err)
	}
	if meta.SchemaVersion == 0 || meta.SchemaVersion > MetadataSchemaVersion {
		return nil, fmt.Errorf("%w: unsupported schema version %d", ErrCorrupt, meta.SchemaVersion)
	}
	return &meta, nil
}

func MetadataExists(dataDir string) bool {
	_, err := os.Stat(metadataPath(dataDir))
	return err == nil
}

func InitializeNodeDir(dataDir, nodeID, clusterID string) (*NodeMetadata, error) {
	if err := os.MkdirAll(dataDir, 0o750); err != nil {
		return nil, fmt.Errorf("storage: mkdir data dir: %w", err)
	}
	for _, sub := range []string{"raft", "kv", "snapshots"} {
		if err := os.MkdirAll(filepath.Join(dataDir, sub), 0o750); err != nil {
			return nil, fmt.Errorf("storage: mkdir %s: %w", sub, err)
		}
	}
	meta := &NodeMetadata{
		SchemaVersion:   MetadataSchemaVersion,
		NodeID:          nodeID,
		ClusterID:       clusterID,
		CreatedUnixNano: time.Now().UnixNano(),
	}
	if err := WriteMetadataAtomic(dataDir, meta); err != nil {
		return nil, err
	}
	return meta, nil
}

func ValidateNodeDir(dataDir, nodeID, clusterID string) (*NodeMetadata, error) {
	meta, err := ReadMetadata(dataDir)
	if err != nil {
		return nil, err
	}
	if meta.NodeID != nodeID {
		return nil, fmt.Errorf("%w: dir has %q, config has %q", ErrForeignNode, meta.NodeID, nodeID)
	}
	if meta.ClusterID != clusterID {
		return nil, fmt.Errorf("%w: dir has %q, config has %q", ErrForeignCluster, meta.ClusterID, clusterID)
	}
	return meta, nil
}

func RaftDir(dataDir string) string      { return filepath.Join(dataDir, "raft") }
func KVDir(dataDir string) string        { return filepath.Join(dataDir, "kv") }
func SnapshotsDir(dataDir string) string { return filepath.Join(dataDir, "snapshots") }
func LockFilePath(dataDir string) string { return filepath.Join(dataDir, "LOCK") }

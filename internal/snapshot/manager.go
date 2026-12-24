package snapshot

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"

	"github.com/hashicorp/raft"
)

type Info struct {
	ID              string `json:"id"`
	LastIndex       uint64 `json:"last_index"`
	LastTerm        uint64 `json:"last_term"`
	GlobalRevision  uint64 `json:"global_revision"`
	CreatedUnixNano int64  `json:"created_unix_nano"`
	SizeBytes       int64  `json:"size_bytes"`
	ChecksumSHA256  string `json:"checksum_sha256"`
	SchemaVersion   uint32 `json:"schema_version"`
}

type payloadHeader struct {
	SchemaVersion   uint32 `json:"schema_version"`
	GlobalRevision  uint64 `json:"global_revision"`
	CreatedUnixNano int64  `json:"created_unix_nano"`
}

type Manager struct {
	store     *raft.FileSnapshotStore
	metaDir   string
	retention int
}

func Open(snapshotsDir string, retention int) (*Manager, *raft.FileSnapshotStore, error) {
	store, err := raft.NewFileSnapshotStore(snapshotsDir, retention, os.Stderr)
	if err != nil {
		return nil, nil, fmt.Errorf("snapshot: open file snapshot store: %w", err)
	}
	metaDir := filepath.Join(snapshotsDir, "meta")
	if err := os.MkdirAll(metaDir, 0o750); err != nil {
		return nil, nil, fmt.Errorf("snapshot: mkdir meta dir: %w", err)
	}
	return &Manager{store: store, metaDir: metaDir, retention: retention}, store, nil
}

func (m *Manager) Store() raft.SnapshotStore {
	return m.store
}

func (m *Manager) sidecarPath(id string) string {
	return filepath.Join(m.metaDir, id+".json")
}

func (m *Manager) IndexAfterCreate(id string) (*Info, error) {
	meta, rc, err := m.store.Open(id)
	if err != nil {
		return nil, fmt.Errorf("snapshot: open %s: %w", id, err)
	}
	defer rc.Close()

	hasher := sha256.New()
	reader := bufio.NewReader(rc)
	firstLine, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return nil, fmt.Errorf("snapshot: read header: %w", err)
	}
	hasher.Write([]byte(firstLine))
	var header payloadHeader
	if err := json.Unmarshal([]byte(firstLine), &header); err != nil {
		return nil, fmt.Errorf("snapshot: decode header: %w", err)
	}
	size := int64(len(firstLine))
	written, err := io.Copy(hasher, reader)
	if err != nil {
		return nil, fmt.Errorf("snapshot: hash payload: %w", err)
	}
	size += written

	info := &Info{
		ID:              id,
		LastIndex:       meta.Index,
		LastTerm:        meta.Term,
		GlobalRevision:  header.GlobalRevision,
		CreatedUnixNano: header.CreatedUnixNano,
		SizeBytes:       size,
		ChecksumSHA256:  hex.EncodeToString(hasher.Sum(nil)),
		SchemaVersion:   header.SchemaVersion,
	}
	if err := m.writeSidecar(info); err != nil {
		return nil, err
	}
	return info, nil
}

func (m *Manager) writeSidecar(info *Info) error {
	data, err := json.MarshalIndent(info, "", "  ")
	if err != nil {
		return err
	}
	tmp := m.sidecarPath(info.ID) + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, m.sidecarPath(info.ID))
}

func (m *Manager) List() ([]*Info, error) {
	raftMetas, err := m.store.List()
	if err != nil {
		return nil, fmt.Errorf("snapshot: list: %w", err)
	}
	out := make([]*Info, 0, len(raftMetas))
	for _, rm := range raftMetas {
		data, err := os.ReadFile(m.sidecarPath(rm.ID))
		if err != nil {
			info, err := m.IndexAfterCreate(rm.ID)
			if err != nil {
				return nil, err
			}
			out = append(out, info)
			continue
		}
		var info Info
		if err := json.Unmarshal(data, &info); err != nil {
			continue
		}
		out = append(out, &info)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedUnixNano > out[j].CreatedUnixNano })
	return out, nil
}

func (m *Manager) Verify(id string) (bool, string, error) {
	data, err := os.ReadFile(m.sidecarPath(id))
	if err != nil {
		return false, "", fmt.Errorf("snapshot: missing metadata for %s: %w", id, err)
	}
	var expected Info
	if err := json.Unmarshal(data, &expected); err != nil {
		return false, "", err
	}
	_, rc, err := m.store.Open(id)
	if err != nil {
		return false, "", fmt.Errorf("snapshot: open %s: %w", id, err)
	}
	defer rc.Close()
	hasher := sha256.New()
	if _, err := io.Copy(hasher, rc); err != nil {
		return false, "", fmt.Errorf("snapshot: read %s: %w", id, err)
	}
	actual := hex.EncodeToString(hasher.Sum(nil))
	if actual != expected.ChecksumSHA256 {
		return false, fmt.Sprintf("checksum mismatch: expected %s got %s", expected.ChecksumSHA256, actual), nil
	}
	if expected.SchemaVersion == 0 || expected.SchemaVersion > 1 {
		return false, fmt.Sprintf("unsupported schema version %d", expected.SchemaVersion), nil
	}
	return true, "checksum and schema version valid", nil
}

func (m *Manager) Latest() (*Info, error) {
	list, err := m.List()
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, nil
	}
	return list[0], nil
}

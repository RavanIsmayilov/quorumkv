package cli

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"time"

	"quorumkv/internal/grpcapi/pb"
)

type archive struct {
	Namespace      string          `json:"namespace"`
	ExportUnixNano int64           `json:"export_unix_nano"`
	Records        []archiveRecord `json:"records"`
	ChecksumSHA256 string          `json:"checksum_sha256"`
}

type archiveRecord struct {
	Key              []byte `json:"key"`
	Value            []byte `json:"value"`
	Revision         uint64 `json:"revision"`
	CreateRevision   uint64 `json:"create_revision"`
	ModRevision      uint64 `json:"mod_revision"`
	ExpireAtUnixNano int64  `json:"expire_at_unix_nano,omitempty"`
	ContentType      string `json:"content_type,omitempty"`
}

func newArchiveRecord(meta *pb.RecordMetadata, value []byte) archiveRecord {
	return archiveRecord{
		Key: meta.Key, Value: value, Revision: meta.Revision, CreateRevision: meta.CreateRevision,
		ModRevision: meta.ModRevision, ExpireAtUnixNano: meta.ExpireAtUnixNano, ContentType: meta.ContentType,
	}
}

func (r archiveRecord) ttlSeconds(now time.Time) (seconds int64, expired bool) {
	if r.ExpireAtUnixNano == 0 {
		return 0, false
	}
	left := time.Unix(0, r.ExpireAtUnixNano).Sub(now)
	if left <= 0 {
		return 0, true
	}
	return max(int64(left.Seconds()), 1), false
}

func (a archive) checksum() (string, error) {
	a.ChecksumSHA256 = ""
	data, err := json.Marshal(a)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

func (a archive) save(path string) error {
	checksum, err := a.checksum()
	if err != nil {
		return err
	}
	a.ChecksumSHA256 = checksum
	data, err := json.MarshalIndent(a, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o600)
}

func loadArchive(path string) (*archive, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var loaded archive
	if err := json.Unmarshal(data, &loaded); err != nil {
		return nil, usageError("%s is not an export file: %v", path, err)
	}
	checksum, err := loaded.checksum()
	if err != nil {
		return nil, err
	}
	if checksum != loaded.ChecksumSHA256 {
		return nil, preconditionError("checksum of %s does not match, the file was changed or damaged", path)
	}
	return &loaded, nil
}

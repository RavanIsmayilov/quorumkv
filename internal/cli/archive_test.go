package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func saveSample(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "export.json")
	sample := archive{Namespace: "default", ExportUnixNano: 1, Records: []archiveRecord{{Key: []byte("a"), Value: []byte("hello"), Revision: 3}}}
	if err := sample.save(path); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestArchiveRoundTrip(t *testing.T) {
	loaded, err := loadArchive(saveSample(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Records) != 1 || string(loaded.Records[0].Value) != "hello" {
		t.Fatalf("unexpected records %+v", loaded.Records)
	}
}

func TestChangedArchiveIsRefused(t *testing.T) {
	path := saveSample(t)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, bytes.Replace(data, []byte(`"revision": 3`), []byte(`"revision": 4`), 1), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadArchive(path); ExitCode(err) != exitFailedPrecondition {
		t.Fatalf("got %v, want a checksum error", err)
	}
}

func TestExpiredRecordIsNotImported(t *testing.T) {
	now := time.Unix(100, 0)
	if _, expired := (archiveRecord{ExpireAtUnixNano: time.Unix(99, 0).UnixNano()}).ttlSeconds(now); !expired {
		t.Fatal("a record from the past counts as live")
	}
	if ttl, expired := (archiveRecord{ExpireAtUnixNano: time.Unix(160, 0).UnixNano()}).ttlSeconds(now); expired || ttl != 60 {
		t.Fatalf("ttl = %d, expired = %t, want 60 seconds", ttl, expired)
	}
}

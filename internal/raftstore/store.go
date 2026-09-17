package raftstore

import (
	"fmt"
	"path/filepath"

	"github.com/hashicorp/raft"
	raftboltdb "github.com/hashicorp/raft-boltdb/v2"
)

type Store struct {
	*raftboltdb.BoltStore
}

func Open(raftDir string) (*Store, error) {
	path := filepath.Join(raftDir, "raft-log.db")
	boltStore, err := raftboltdb.NewBoltStore(path)
	if err != nil {
		return nil, fmt.Errorf("raftstore: open log/stable store: %w", err)
	}
	return &Store{BoltStore: boltStore}, nil
}

func (s *Store) LogStore() raft.LogStore {
	return s.BoltStore
}

func (s *Store) StableStore() raft.StableStore {
	return s.BoltStore
}

func (s *Store) Close() error {
	return s.BoltStore.Close()
}

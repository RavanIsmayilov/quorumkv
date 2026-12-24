package raftstore

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/hashicorp/raft"

	"quorumkv/internal/command"
)

type Entry struct {
	Index uint64
	Term  uint64
	Kind  string
}

func (s *Store) Tail(limit uint64) ([]Entry, error) {
	first, err := s.FirstIndex()
	if err != nil {
		return nil, fmt.Errorf("raftstore: read first index: %w", err)
	}
	last, err := s.LastIndex()
	if err != nil {
		return nil, fmt.Errorf("raftstore: read last index: %w", err)
	}
	if last == 0 {
		return nil, nil
	}
	if last >= limit {
		first = max(first, last-limit+1)
	}
	entries := make([]Entry, 0, last-first+1)
	for index := first; index <= last; index++ {
		var log raft.Log
		if err := s.GetLog(index, &log); errors.Is(err, raft.ErrLogNotFound) {
			continue
		} else if err != nil {
			return nil, fmt.Errorf("raftstore: read log %d: %w", index, err)
		}
		entries = append(entries, Entry{Index: log.Index, Term: log.Term, Kind: kindOf(&log)})
	}
	return entries, nil
}

func kindOf(log *raft.Log) string {
	switch log.Type {
	case raft.LogCommand:
		return commandKind(log.Data)
	case raft.LogNoop:
		return "new_leader"
	case raft.LogBarrier:
		return "read_check"
	case raft.LogConfiguration:
		return "membership"
	default:
		return "unknown"
	}
}

func commandKind(data []byte) string {
	var header struct {
		Type command.Type `json:"type"`
	}
	if err := json.Unmarshal(data, &header); err != nil {
		return "unknown"
	}
	return header.Type.String()
}

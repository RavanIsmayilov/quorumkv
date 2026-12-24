package raftstore

import (
	"testing"

	"github.com/hashicorp/raft"

	"quorumkv/internal/command"
)

func TestTail(t *testing.T) {
	store, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if entries, err := store.Tail(5); err != nil || len(entries) != 0 {
		t.Fatalf("empty store returned %v, %v", entries, err)
	}
	put, err := command.Encode(&command.Command{Type: command.TypePut, Key: []byte("a")})
	if err != nil {
		t.Fatal(err)
	}
	logs := []*raft.Log{
		{Index: 1, Term: 1, Type: raft.LogConfiguration},
		{Index: 2, Term: 2, Type: raft.LogNoop},
		{Index: 3, Term: 2, Type: raft.LogCommand, Data: put},
	}
	if err := store.StoreLogs(logs); err != nil {
		t.Fatal(err)
	}
	entries, err := store.Tail(2)
	if err != nil {
		t.Fatal(err)
	}
	want := []Entry{{Index: 2, Term: 2, Kind: "new_leader"}, {Index: 3, Term: 2, Kind: "put"}}
	if len(entries) != 2 || entries[0] != want[0] || entries[1] != want[1] {
		t.Fatalf("tail = %+v, want %+v", entries, want)
	}
	if all, _ := store.Tail(10); len(all) != 3 {
		t.Fatalf("tail of 10 returned %d entries, want 3", len(all))
	}
}

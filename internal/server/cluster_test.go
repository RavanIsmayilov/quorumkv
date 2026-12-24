package server

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"path/filepath"
	"testing"
	"time"

	"quorumkv/internal/client"
	"quorumkv/internal/config"
	"quorumkv/internal/grpcapi/pb"
	"quorumkv/internal/node"
	"quorumkv/internal/storage"
)

const waitLimit = 15 * time.Second

type member struct {
	cfg    *config.Config
	server *Server
	cancel context.CancelFunc
	done   chan error
}

type testCluster struct {
	t       *testing.T
	members map[string]*member
}

func startCluster(t *testing.T, size int) *testCluster {
	t.Helper()
	c := &testCluster{t: t, members: make(map[string]*member)}
	var first *config.Config
	for i := range size {
		cfg := testConfig(t, fmt.Sprintf("node%d", i+1))
		c.members[cfg.NodeID] = &member{cfg: cfg}
		if first == nil {
			first = cfg
			continue
		}
		first.Bootstrap.Peers = append(first.Bootstrap.Peers, cfg.NodeID+"@"+cfg.RaftAddress)
		initialize(t, cfg)
	}
	if err := node.Bootstrap(first, slog.New(slog.DiscardHandler)); err != nil {
		t.Fatal(err)
	}
	for id := range c.members {
		c.start(id)
	}
	t.Cleanup(c.stopAll)
	return c
}

func testConfig(t *testing.T, id string) *config.Config {
	cfg := config.Default()
	cfg.NodeID = id
	cfg.DataDir = filepath.Join(t.TempDir(), id)
	cfg.ClientAddress, cfg.AdminAddress = freeAddress(t), freeAddress(t)
	cfg.RaftAddress, cfg.MetricsAddress = freeAddress(t), freeAddress(t)
	cfg.Auth.Enabled = false
	cfg.ShutdownTimeout = 3 * time.Second
	cfg.RaftTimeouts.HeartbeatTimeout = 300 * time.Millisecond
	cfg.RaftTimeouts.ElectionTimeout = 300 * time.Millisecond
	cfg.RaftTimeouts.LeaderLeaseTimeout = 200 * time.Millisecond
	return cfg
}

func initialize(t *testing.T, cfg *config.Config) {
	t.Helper()
	if _, err := storage.InitializeNodeDir(cfg.DataDir, cfg.NodeID, cfg.ClusterID); err != nil {
		t.Fatal(err)
	}
}

func freeAddress(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	return listener.Addr().String()
}

func (c *testCluster) start(id string) {
	c.t.Helper()
	m := c.members[id]
	server, err := Open(m.cfg, slog.New(slog.DiscardHandler))
	if err != nil {
		c.t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	m.server, m.cancel, m.done = server, cancel, make(chan error, 1)
	go func() { m.done <- server.Run(ctx) }()
}

func (c *testCluster) stop(id string) {
	c.t.Helper()
	m := c.members[id]
	if m.server == nil {
		return
	}
	m.cancel()
	if err := <-m.done; err != nil {
		c.t.Errorf("%s stopped with %v", id, err)
	}
	m.server = nil
}

func (c *testCluster) stopAll() {
	for id := range c.members {
		c.stop(id)
	}
}

func (c *testCluster) leader() string {
	c.t.Helper()
	var leader string
	c.eventually("a leader that every running node agrees on", func() bool {
		seen := make(map[string]struct{})
		for _, m := range c.members {
			if m.server != nil {
				leader = m.server.Node().Cluster().LeaderID()
				seen[leader] = struct{}{}
			}
		}
		return len(seen) == 1 && leader != "" && c.members[leader].server != nil
	})
	return leader
}

func (c *testCluster) eventually(what string, condition func() bool) {
	c.t.Helper()
	deadline := time.Now().Add(waitLimit)
	for !condition() {
		if time.Now().After(deadline) {
			c.t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func (c *testCluster) client(address func(*config.Config) string) *client.Client {
	c.t.Helper()
	addresses := make([]string, 0, len(c.members))
	for _, m := range c.members {
		addresses = append(addresses, address(m.cfg))
	}
	connected, err := client.New(client.Options{Addresses: addresses})
	if err != nil {
		c.t.Fatal(err)
	}
	c.t.Cleanup(func() { _ = connected.Close() })
	return connected
}

func (c *testCluster) increment(id string) int64 {
	c.t.Helper()
	connected := c.client(func(cfg *config.Config) string { return cfg.ClientAddress })
	var value int64
	err := connected.WithLeaderRetry(c.t.Context(), func(ctx context.Context, address string) error {
		kv, err := connected.KV(address)
		if err != nil {
			return err
		}
		resp, err := kv.Increment(ctx, &pb.IncrementRequest{Meta: &pb.RequestMeta{IdempotencyKey: id}, Key: []byte("hits"), Delta: 1})
		if err == nil {
			value = resp.Value
		}
		return err
	})
	if err != nil {
		c.t.Fatal(err)
	}
	return value
}

func (c *testCluster) staleValue(id string) string {
	connected := c.client(func(cfg *config.Config) string { return cfg.ClientAddress })
	kv, err := connected.KV(c.members[id].cfg.ClientAddress)
	if err != nil {
		c.t.Fatal(err)
	}
	resp, err := kv.Get(c.t.Context(), &pb.GetRequest{Key: []byte("hits"), Consistency: pb.ConsistencyStale})
	if err != nil {
		return ""
	}
	return string(resp.Value)
}

func TestClusterKeepsWorkingWhenTheLeaderStops(t *testing.T) {
	c := startCluster(t, 3)
	old := c.leader()
	c.increment("one")
	c.stop(old)

	if got := c.increment("two"); got != 2 {
		t.Fatalf("hits = %d after the leader stopped, want 2", got)
	}
	current := c.leader()
	if current == old {
		t.Fatalf("%s still leads after it stopped", old)
	}
	c.eventually("the leader to notice the stopped node", func() bool { return !c.reachable(current, old) })

	c.start(old)
	c.eventually("the restarted node to catch up", func() bool { return c.staleValue(old) == "2" })
	c.eventually("the leader to see the node again", func() bool { return c.reachable(c.leader(), old) })
}

func (c *testCluster) reachable(leader, peer string) bool {
	status, err := c.members[leader].server.Node().Cluster().Status()
	if err != nil {
		c.t.Fatal(err)
	}
	for _, p := range status.Peers {
		if p.NodeID == peer {
			return p.Reachable
		}
	}
	return false
}

func TestRestartedClusterKeepsItsCounters(t *testing.T) {
	c := startCluster(t, 3)
	for i := range 5 {
		c.increment(fmt.Sprint(i))
	}
	c.stopAll()
	for id := range c.members {
		c.start(id)
	}
	if got := c.increment("last"); got != 6 {
		t.Fatalf("hits = %d after a restart, want 6", got)
	}
}

func TestMinorityRefusesWrites(t *testing.T) {
	c := startCluster(t, 3)
	leader := c.leader()
	for id := range c.members {
		if id != leader {
			c.stop(id)
		}
	}
	survivor := c.members[leader].server.Node()
	c.eventually("the lone node to give up leadership", func() bool { return !survivor.Cluster().QuorumAvailable() })
	kv, err := c.client(func(cfg *config.Config) string { return cfg.ClientAddress }).KV(c.members[leader].cfg.ClientAddress)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := kv.Put(t.Context(), &pb.PutRequest{Key: []byte("a"), Value: []byte("1")}); err == nil {
		t.Fatal("a node without a majority accepted a write")
	}
}

func TestAddedNodeCanBePromoted(t *testing.T) {
	c := startCluster(t, 1)
	c.leader()
	cfg := testConfig(t, "node2")
	initialize(t, cfg)
	c.members[cfg.NodeID] = &member{cfg: cfg}
	c.start(cfg.NodeID)

	membership := c.members["node1"].server.Node().Cluster()
	if _, err := membership.AddNode(cfg.NodeID, cfg.RaftAddress, false); err != nil {
		t.Fatal(err)
	}
	if _, err := membership.PromoteNode(cfg.NodeID); err != nil {
		t.Fatal(err)
	}
	status, err := membership.Status()
	if err != nil {
		t.Fatal(err)
	}
	for _, peer := range status.Peers {
		if !peer.Voter || peer.RaftAddress == "" {
			t.Fatalf("unexpected member %+v", peer)
		}
	}
	if got := c.increment("one"); got != 1 {
		t.Fatalf("hits = %d, want 1", got)
	}
}

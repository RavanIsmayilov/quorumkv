package console_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"math/rand/v2"
	"net"
	"net/http"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"quorumkv/internal/client"
	"quorumkv/internal/console"
	"quorumkv/internal/lab"
)

const waitLimit = 20 * time.Second

type page struct {
	t   *testing.T
	url string
}

func openPage(t *testing.T) *page {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	cluster, err := lab.Open(ctx, lab.Options{Dir: t.TempDir(), Nodes: 3, BasePort: 20_000 + rand.IntN(200)*100, ServerBinary: buildServer(t)})
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	finished := make(chan error, 1)
	t.Cleanup(func() {
		cancel()
		if err := <-finished; err != nil {
			t.Error(err)
		}
		if err := cluster.Close(); err != nil {
			t.Error(err)
		}
	})
	options := optionsFor(t, ctx, cluster)
	go func() { finished <- console.Run(ctx, options) }()
	p := &page{t: t, url: "http://" + options.Listen}
	p.waitUntilOpen()
	p.waitFor("a leader", func(state console.State) bool { return state.LeaderID != "" && running(state) == 3 })
	return p
}

func (p *page) waitUntilOpen() {
	p.t.Helper()
	deadline := time.Now().Add(waitLimit)
	for {
		response, err := http.Get(p.url + "/healthz")
		if err == nil {
			response.Body.Close()
			return
		}
		if time.Now().After(deadline) {
			p.t.Fatal(err)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func buildServer(t *testing.T) string {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "quorumkv-server")
	if output, err := exec.Command("go", "build", "-o", binary, "quorumkv/cmd/quorumkv-server").CombinedOutput(); err != nil {
		t.Fatalf("build the server: %v: %s", err, output)
	}
	return binary
}

func optionsFor(t *testing.T, ctx context.Context, cluster *lab.Lab) console.Options {
	t.Helper()
	token, err := cluster.Token(ctx)
	if err != nil {
		t.Fatal(err)
	}
	options := console.Options{Listen: freeAddress(t), Control: cluster, Logger: slog.New(slog.DiscardHandler)}
	var clientAddresses, adminAddresses []string
	for _, cfg := range cluster.Configs() {
		options.Members = append(options.Members, console.Member{ID: cfg.NodeID, ClientAddress: cfg.ClientAddress, AdminAddress: cfg.AdminAddress})
		clientAddresses = append(clientAddresses, cfg.ClientAddress)
		adminAddresses = append(adminAddresses, cfg.AdminAddress)
	}
	options.KV, options.Admin = connect(t, clientAddresses, token), connect(t, adminAddresses, token)
	options.Writer = console.NewWriter(options.KV)
	return options
}

func connect(t *testing.T, addresses []string, token string) *client.Client {
	t.Helper()
	c, err := client.New(client.Options{Addresses: addresses, Token: token})
	if err != nil {
		t.Fatal(err)
	}
	return c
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

func running(state console.State) int {
	count := 0
	for _, node := range state.Nodes {
		if node.Status == console.StatusRunning {
			count++
		}
	}
	return count
}

func (p *page) send(method, path string, body, into any) int {
	p.t.Helper()
	payload, err := json.Marshal(body)
	if err != nil {
		p.t.Fatal(err)
	}
	request, err := http.NewRequestWithContext(p.t.Context(), method, p.url+"/api"+path, bytes.NewReader(payload))
	if err != nil {
		p.t.Fatal(err)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		p.t.Fatal(err)
	}
	defer response.Body.Close()
	content, err := io.ReadAll(response.Body)
	if err != nil {
		p.t.Fatal(err)
	}
	if into != nil {
		if err := json.Unmarshal(content, into); err != nil {
			p.t.Fatalf("%s %s answered %s", method, path, content)
		}
	}
	return response.StatusCode
}

func (p *page) state() console.State {
	var state console.State
	p.send(http.MethodGet, "/state", nil, &state)
	return state
}

func (p *page) waitFor(what string, condition func(console.State) bool) console.State {
	p.t.Helper()
	deadline := time.Now().Add(waitLimit)
	for {
		state := p.state()
		if condition(state) {
			return state
		}
		if time.Now().After(deadline) {
			p.t.Fatalf("timed out waiting for %s: %+v", what, state)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func (p *page) changes(ctx context.Context) <-chan string {
	p.t.Helper()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, p.url+"/api/namespaces/default/changes?prefix=order:", nil)
	if err != nil {
		p.t.Fatal(err)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		p.t.Fatal(err)
	}
	lines := make(chan string, 100)
	go func() {
		defer response.Body.Close()
		scanner := bufio.NewScanner(response.Body)
		for scanner.Scan() {
			lines <- scanner.Text()
		}
	}()
	return lines
}

func (p *page) expectChange(lines <-chan string, key string) {
	p.t.Helper()
	timeout := time.After(waitLimit)
	for {
		select {
		case line := <-lines:
			if strings.Contains(line, `"key":"`+key+`"`) {
				return
			}
		case <-timeout:
			p.t.Fatalf("the change of %s never arrived", key)
		}
	}
}

func TestConsoleSurvivesTheLossOfTheLeader(t *testing.T) {
	p := openPage(t)
	before := p.waitFor("test writes", func(state console.State) bool { return state.Writer.Acknowledged >= 2 })
	lines := p.changes(t.Context())
	if code := p.send(http.MethodPut, "/namespaces/default/keys", map[string]any{"key": "order:1", "value": "paid"}, nil); code != http.StatusOK {
		t.Fatalf("write answered %d", code)
	}
	p.expectChange(lines, "order:1")

	if code := p.send(http.MethodPost, "/nodes/"+before.LeaderID+"/stop", nil, nil); code != http.StatusOK {
		t.Fatalf("stop answered %d", code)
	}
	after := p.waitFor("writes under a new leader", func(state console.State) bool {
		return state.LeaderID != "" && state.LeaderID != before.LeaderID && state.Writer.Acknowledged > before.Writer.Acknowledged+2
	})
	if after.Writer.Lost != 0 || after.Failover == nil || after.Failover.From != before.LeaderID {
		t.Fatalf("lost = %d, failover = %+v", after.Writer.Lost, after.Failover)
	}
	p.send(http.MethodPut, "/namespaces/default/keys", map[string]any{"key": "order:2", "value": "paid"}, nil)
	p.expectChange(lines, "order:2")

	p.send(http.MethodPost, "/nodes/"+before.LeaderID+"/start", nil, nil)
	p.waitFor("the stopped node to catch up", func(state console.State) bool {
		return running(state) == 3 && state.Events[0].Kind == console.EventCaughtUp
	})
}

func TestMinorityRefusesWritesInTheConsole(t *testing.T) {
	p := openPage(t)
	state := p.state()
	for _, node := range state.Nodes[1:] {
		p.send(http.MethodPost, "/nodes/"+node.ID+"/stop", nil, nil)
	}
	p.waitFor("the lone node to give up", func(state console.State) bool { return state.LeaderID == "" })
	var problem struct{ Message string }
	code := p.send(http.MethodPut, "/namespaces/default/keys", map[string]any{"key": "a", "value": "1"}, &problem)
	if code != http.StatusServiceUnavailable || !strings.Contains(problem.Message, "majority") {
		t.Fatalf("write answered %d %q", code, problem.Message)
	}
}

func TestConsoleManagesDataAndTokens(t *testing.T) {
	p := openPage(t)
	p.send(http.MethodPut, "/writer", map[string]bool{"running": false}, nil)
	if code := p.send(http.MethodPost, "/namespaces", map[string]any{"name": "shop", "maxKeys": 1}, nil); code != http.StatusCreated {
		t.Fatalf("create namespace answered %d", code)
	}
	p.send(http.MethodPut, "/namespaces/shop/keys", map[string]any{"key": "a/b c", "value": "1", "ttlSeconds": 60}, nil)
	if code := p.send(http.MethodPut, "/namespaces/shop/keys", map[string]any{"key": "second", "value": "1"}, nil); code != http.StatusRequestEntityTooLarge {
		t.Fatalf("a write over the quota answered %d", code)
	}
	var keys struct {
		Records []struct {
			Key       string
			ExpiresAt int64
		}
	}
	p.send(http.MethodGet, "/namespaces/shop/keys?prefix=a", nil, &keys)
	if len(keys.Records) != 1 || keys.Records[0].Key != "a/b c" || keys.Records[0].ExpiresAt == 0 {
		t.Fatalf("keys = %+v", keys)
	}
	var deleted struct{ Existed bool }
	if p.send(http.MethodDelete, "/namespaces/shop/keys?key=a%2Fb+c", nil, &deleted); !deleted.Existed {
		t.Fatal("the key was not deleted")
	}
	if code := p.send(http.MethodDelete, "/namespaces/default/keys?key=console:writes", nil, nil); code != http.StatusConflict {
		t.Fatalf("deleting the key of the test writer answered %d", code)
	}

	var tokens []struct{ ID string }
	p.send(http.MethodGet, "/tokens", nil, &tokens)
	if code := p.send(http.MethodDelete, "/tokens/"+tokens[0].ID, nil, nil); code != http.StatusConflict {
		t.Fatalf("the console revoked its own token and answered %d", code)
	}
	var created struct{ ID, Value string }
	p.send(http.MethodPost, "/tokens", map[string]any{"permissions": []string{"read"}}, &created)
	if code := p.send(http.MethodDelete, "/tokens/"+created.ID, nil, nil); code != http.StatusOK || created.Value == "" {
		t.Fatalf("revoke answered %d", code)
	}

	var snapshot struct{ ID string }
	p.send(http.MethodPost, "/nodes/node2/snapshots", nil, &snapshot)
	var verdict struct{ Valid bool }
	if p.send(http.MethodPost, "/nodes/node2/snapshots/"+snapshot.ID+"/verify", nil, &verdict); !verdict.Valid {
		t.Fatal("the new snapshot is not valid")
	}
}

func TestConsoleRefusesForeignPages(t *testing.T) {
	p := openPage(t)
	for name, change := range map[string]func(*http.Request){
		"another origin": func(r *http.Request) { r.Header.Set("Origin", "https://example.com") },
		"another host":   func(r *http.Request) { r.Host = "example.com" },
	} {
		request, err := http.NewRequestWithContext(t.Context(), http.MethodPost, p.url+"/api/nodes/node1/stop", nil)
		if err != nil {
			t.Fatal(err)
		}
		change(request)
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		if response.StatusCode != http.StatusForbidden {
			t.Errorf("%s answered %d", name, response.StatusCode)
		}
	}
}

func TestConsoleStopsWithAnUnusedConnection(t *testing.T) {
	var unused net.Conn
	t.Run("open and stop", func(t *testing.T) {
		p := openPage(t)
		connection, err := net.Dial("tcp", strings.TrimPrefix(p.url, "http://"))
		if err != nil {
			t.Fatal(err)
		}
		unused = connection
	})
	if unused != nil {
		unused.Close()
	}
}

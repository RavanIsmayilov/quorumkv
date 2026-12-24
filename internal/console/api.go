package console

import (
	"context"
	"net/http"
	"time"

	"quorumkv/internal/client"
)

const requestTimeout = 10 * time.Second

type API struct {
	monitor *Monitor
	writer  *Writer
	kv      *client.Client
	admin   *client.Client
	life    context.Context
}

func NewAPI(life context.Context, monitor *Monitor, writer *Writer, kv, admin *client.Client) *API {
	return &API{life: life, monitor: monitor, writer: writer, kv: kv, admin: admin}
}

func (a *API) Handler() http.Handler {
	mux := http.NewServeMux()
	for pattern, handle := range map[string]action{
		"GET /api/state":                                     a.getState,
		"PUT /api/leader":                                    a.moveLeadership,
		"PUT /api/writer":                                    a.setWriter,
		"POST /api/nodes/{node}/stop":                        a.stopNode,
		"POST /api/nodes/{node}/start":                       a.startNode,
		"POST /api/nodes/{node}/snapshots":                   a.createSnapshot,
		"POST /api/nodes/{node}/snapshots/{snapshot}/verify": a.verifySnapshot,
		"GET /api/snapshots":                                 a.listSnapshots,
		"GET /api/tokens":                                    a.listTokens,
		"POST /api/tokens":                                   a.createToken,
		"DELETE /api/tokens/{token}":                         a.revokeToken,
		"GET /api/namespaces":                                a.listNamespaces,
		"POST /api/namespaces":                               a.createNamespace,
		"DELETE /api/namespaces/{namespace}":                 a.deleteNamespace,
		"GET /api/namespaces/{namespace}/keys":               a.listKeys,
		"PUT /api/namespaces/{namespace}/keys":               a.putKey,
		"DELETE /api/namespaces/{namespace}/keys":            a.deleteKey,
	} {
		mux.Handle(pattern, withTimeout(handle))
	}
	mux.Handle("GET /api/state/stream", action(a.streamState))
	mux.Handle("GET /api/namespaces/{namespace}/changes", action(a.streamChanges))
	mux.HandleFunc("/api/", func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, notFound("There is no such address in the console API."))
	})
	return mux
}

func withTimeout(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
		defer cancel()
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

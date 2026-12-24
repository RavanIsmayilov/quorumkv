package console

import (
	"context"
	"net/http"
	"unicode/utf8"

	"quorumkv/internal/client"
	"quorumkv/internal/grpcapi/pb"
)

const (
	keysPerPage      = 50
	defaultNamespace = "default"
)

type record struct {
	Key       string `json:"key"`
	Value     string `json:"value"`
	Bytes     int    `json:"bytes"`
	Binary    bool   `json:"binary"`
	Revision  uint64 `json:"revision"`
	ExpiresAt int64  `json:"expiresAt"`
}

type recordPage struct {
	Records []record `json:"records"`
	Next    string   `json:"next"`
	NodeID  string   `json:"nodeId"`
}

type namespaceView struct {
	Name     string `json:"name"`
	Keys     int64  `json:"keys"`
	Bytes    int64  `json:"bytes"`
	MaxKeys  int64  `json:"maxKeys"`
	MaxBytes int64  `json:"maxBytes"`
}

func (a *API) listKeys(w http.ResponseWriter, r *http.Request) error {
	query := r.URL.Query()
	request := &pb.ListRequest{
		Namespace: r.PathValue("namespace"), Prefix: []byte(query.Get("prefix")), StartAfter: []byte(query.Get("after")),
		Limit: keysPerPage, Consistency: pb.ConsistencyStale,
	}
	page, member, err := askAny(r.Context(), a, a.kv, clientAddress, (*client.Client).KV, func(ctx context.Context, kv pb.KeyValueServiceClient) (*pb.ListResponse, error) {
		return kv.List(ctx, request)
	})
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, toRecordPage(page, member.ID))
}

func toRecordPage(page *pb.ListResponse, nodeID string) recordPage {
	records := make([]record, 0, len(page.Items))
	for i, item := range page.Items {
		text, binary := asText(page.Values[i])
		records = append(records, record{
			Key: string(item.Key), Value: text, Bytes: len(page.Values[i]), Binary: binary,
			Revision: item.ModRevision, ExpiresAt: toMillis(item.ExpireAtUnixNano),
		})
	}
	next := ""
	if page.Truncated && len(records) > 0 {
		next = records[len(records)-1].Key
	}
	return recordPage{Records: records, Next: next, NodeID: nodeID}
}

func (a *API) putKey(w http.ResponseWriter, r *http.Request) error {
	body, err := readBody[struct {
		Key        string `json:"key"`
		Value      string `json:"value"`
		TTLSeconds int64  `json:"ttlSeconds"`
	}](w, r)
	if err != nil {
		return err
	}
	if body.Key == "" {
		return badRequest("The key must not be empty.")
	}
	if body.TTLSeconds < 0 {
		return badRequest("The time to live must not be negative.")
	}
	if err := a.mayChange(r.PathValue("namespace"), body.Key); err != nil {
		return err
	}
	meta := client.WriteMeta()
	resp, err := client.Call(r.Context(), a.kv, (*client.Client).KV, func(ctx context.Context, kv pb.KeyValueServiceClient) (*pb.PutResponse, error) {
		return kv.Put(ctx, &pb.PutRequest{
			Meta: meta, Namespace: r.PathValue("namespace"), Key: []byte(body.Key), Value: []byte(body.Value), TTLSeconds: body.TTLSeconds,
		})
	})
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, map[string]uint64{"revision": resp.Metadata.ModRevision})
}

func (a *API) mayChange(namespace, key string) error {
	if a.writer != nil && namespace == defaultNamespace && key == writerKey {
		return conflict("The test writer counts with this key, so the console does not change it.")
	}
	return nil
}

func (a *API) deleteKey(w http.ResponseWriter, r *http.Request) error {
	key := r.URL.Query().Get("key")
	if err := a.mayChange(r.PathValue("namespace"), key); err != nil {
		return err
	}
	meta := client.WriteMeta()
	resp, err := client.Call(r.Context(), a.kv, (*client.Client).KV, func(ctx context.Context, kv pb.KeyValueServiceClient) (*pb.DeleteResponse, error) {
		return kv.Delete(ctx, &pb.DeleteRequest{Meta: meta, Namespace: r.PathValue("namespace"), Key: []byte(key)})
	})
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, map[string]bool{"existed": resp.Existed})
}

func (a *API) listNamespaces(w http.ResponseWriter, r *http.Request) error {
	resp, _, err := askAny(r.Context(), a, a.kv, clientAddress, (*client.Client).Namespace, func(ctx context.Context, namespaces pb.NamespaceServiceClient) (*pb.ListNamespacesResponse, error) {
		return namespaces.ListNamespaces(ctx, &pb.ListNamespacesRequest{})
	})
	if err != nil {
		return err
	}
	views := make([]namespaceView, 0, len(resp.Namespaces))
	for _, info := range resp.Namespaces {
		views = append(views, toNamespaceView(info))
	}
	return writeJSON(w, http.StatusOK, views)
}

func toNamespaceView(info *pb.NamespaceInfo) namespaceView {
	view := namespaceView{Name: info.Name, Keys: info.KeyCount, Bytes: info.StoredBytes}
	if info.Quota != nil {
		view.MaxKeys, view.MaxBytes = info.Quota.MaxKeys, info.Quota.MaxBytes
	}
	return view
}

func (a *API) createNamespace(w http.ResponseWriter, r *http.Request) error {
	body, err := readBody[struct {
		Name    string `json:"name"`
		MaxKeys int64  `json:"maxKeys"`
	}](w, r)
	if err != nil {
		return err
	}
	meta := client.WriteMeta()
	resp, err := client.Call(r.Context(), a.kv, (*client.Client).Namespace, func(ctx context.Context, namespaces pb.NamespaceServiceClient) (*pb.CreateNamespaceResponse, error) {
		return namespaces.CreateNamespace(ctx, &pb.CreateNamespaceRequest{Meta: meta, Name: body.Name, Quota: &pb.NamespaceQuota{MaxKeys: body.MaxKeys}})
	})
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusCreated, toNamespaceView(resp.Info))
}

func (a *API) deleteNamespace(w http.ResponseWriter, r *http.Request) error {
	meta := client.WriteMeta()
	resp, err := client.Call(r.Context(), a.kv, (*client.Client).Namespace, func(ctx context.Context, namespaces pb.NamespaceServiceClient) (*pb.DeleteNamespaceResponse, error) {
		return namespaces.DeleteNamespace(ctx, &pb.DeleteNamespaceRequest{Meta: meta, Name: r.PathValue("namespace"), Force: true, Confirm: true})
	})
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, map[string]bool{"deleted": resp.Deleted})
}

func asText(value []byte) (text string, binary bool) {
	if utf8.Valid(value) {
		return string(value), false
	}
	return "", true
}

func toMillis(unixNano int64) int64 { return unixNano / 1_000_000 }

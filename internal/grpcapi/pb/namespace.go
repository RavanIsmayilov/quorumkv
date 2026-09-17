package pb

type NamespaceQuota struct {
	MaxKeys      int64 `json:"max_keys,omitempty"`
	MaxBytes     int64 `json:"max_bytes,omitempty"`
	MaxKeySize   int64 `json:"max_key_size,omitempty"`
	MaxValueSize int64 `json:"max_value_size,omitempty"`
}

type NamespaceInfo struct {
	Name           string          `json:"name"`
	Quota          *NamespaceQuota `json:"quota,omitempty"`
	KeyCount       int64           `json:"key_count"`
	StoredBytes    int64           `json:"stored_bytes"`
	CreateRevision uint64          `json:"create_revision"`
}

type CreateNamespaceRequest struct {
	Meta  *RequestMeta    `json:"meta,omitempty"`
	Name  string          `json:"name"`
	Quota *NamespaceQuota `json:"quota,omitempty"`
}

type CreateNamespaceResponse struct {
	Info       *NamespaceInfo `json:"info,omitempty"`
	LeaderHint *LeaderHint    `json:"leader_hint,omitempty"`
}

type GetNamespaceRequest struct {
	Meta *RequestMeta `json:"meta,omitempty"`
	Name string       `json:"name"`
}

type GetNamespaceResponse struct {
	Info *NamespaceInfo `json:"info,omitempty"`
}

type ListNamespacesRequest struct {
	Meta *RequestMeta `json:"meta,omitempty"`
}

type ListNamespacesResponse struct {
	Namespaces []*NamespaceInfo `json:"namespaces,omitempty"`
}

type DeleteNamespaceRequest struct {
	Meta    *RequestMeta `json:"meta,omitempty"`
	Name    string       `json:"name"`
	Force   bool         `json:"force,omitempty"`
	Confirm bool         `json:"confirm,omitempty"`
}

type DeleteNamespaceResponse struct {
	Deleted    bool        `json:"deleted"`
	LeaderHint *LeaderHint `json:"leader_hint,omitempty"`
}

type NamespaceStatsRequest struct {
	Meta *RequestMeta `json:"meta,omitempty"`
	Name string       `json:"name"`
}

type NamespaceStatsResponse struct {
	Info *NamespaceInfo `json:"info,omitempty"`
}

package pb

type CreateTokenRequest struct {
	Meta        *RequestMeta `json:"meta,omitempty"`
	Namespaces  []string     `json:"namespaces,omitempty"`
	Permissions []string     `json:"permissions"`
	TTLSeconds  int64        `json:"ttl_seconds,omitempty"`
}

type CreateTokenResponse struct {
	TokenID    string      `json:"token_id"`
	TokenValue string      `json:"token_value"`
	LeaderHint *LeaderHint `json:"leader_hint,omitempty"`
}

type ListTokensRequest struct {
	Meta *RequestMeta `json:"meta,omitempty"`
}

type TokenInfo struct {
	TokenID         string   `json:"token_id"`
	Enabled         bool     `json:"enabled"`
	ExpiresUnixNano int64    `json:"expires_unix_nano,omitempty"`
	Namespaces      []string `json:"namespaces,omitempty"`
	Permissions     []string `json:"permissions,omitempty"`
	CreatedUnixNano int64    `json:"created_unix_nano"`
	RevokedUnixNano int64    `json:"revoked_unix_nano,omitempty"`
}

type ListTokensResponse struct {
	Tokens []*TokenInfo `json:"tokens,omitempty"`
}

type RevokeTokenRequest struct {
	Meta    *RequestMeta `json:"meta,omitempty"`
	TokenID string       `json:"token_id"`
}

type RevokeTokenResponse struct {
	Revoked    bool        `json:"revoked"`
	LeaderHint *LeaderHint `json:"leader_hint,omitempty"`
}

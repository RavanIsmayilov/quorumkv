package command

import (
	"encoding/json"
	"fmt"
)

const SchemaVersion uint32 = 1

type Type uint8

const (
	TypeUnspecified Type = iota
	TypePut
	TypeDelete
	TypeBatchMutate
	TypeCompareAndSwap
	TypeCompareAndDelete
	TypeIncrement
	TypeTTLSet
	TypeTTLUpdate
	TypeTTLRemove
	TypeExpireDelete
	TypeCreateNamespace
	TypeDeleteNamespace
	TypeUpsertToken
	TypeRevokeToken
	TypeIdempotencyCleanup
)

func (t Type) String() string {
	switch t {
	case TypePut:
		return "put"
	case TypeDelete:
		return "delete"
	case TypeBatchMutate:
		return "batch_mutate"
	case TypeCompareAndSwap:
		return "compare_and_swap"
	case TypeCompareAndDelete:
		return "compare_and_delete"
	case TypeIncrement:
		return "increment"
	case TypeTTLSet:
		return "ttl_set"
	case TypeTTLUpdate:
		return "ttl_update"
	case TypeTTLRemove:
		return "ttl_remove"
	case TypeExpireDelete:
		return "expire_delete"
	case TypeCreateNamespace:
		return "create_namespace"
	case TypeDeleteNamespace:
		return "delete_namespace"
	case TypeUpsertToken:
		return "upsert_token"
	case TypeRevokeToken:
		return "revoke_token"
	case TypeIdempotencyCleanup:
		return "idempotency_cleanup"
	default:
		return "unspecified"
	}
}

type CasCondition uint8

const (
	CasUnspecified CasCondition = iota
	CasNotExists
	CasValueHash
	CasModRevision
	CasValueEquals
)

type OpType uint8

const (
	OpUnspecified OpType = iota
	OpPut
	OpDelete
)

type Op struct {
	Type        OpType `json:"type"`
	Key         []byte `json:"key"`
	Value       []byte `json:"value,omitempty"`
	ContentType string `json:"content_type,omitempty"`
	TTLSeconds  int64  `json:"ttl_seconds,omitempty"`
}

type ExpireTarget struct {
	Namespace        string `json:"namespace"`
	Key              []byte `json:"key"`
	ExpectedRevision uint64 `json:"expected_revision"`
}

type NamespaceQuota struct {
	MaxKeys      int64 `json:"max_keys"`
	MaxBytes     int64 `json:"max_bytes"`
	MaxKeySize   int64 `json:"max_key_size"`
	MaxValueSize int64 `json:"max_value_size"`
}

type TokenPayload struct {
	TokenID         string   `json:"token_id"`
	SecretHash      string   `json:"secret_hash"`
	Enabled         bool     `json:"enabled"`
	ExpiresUnixNano int64    `json:"expires_unix_nano,omitempty"`
	Namespaces      []string `json:"namespaces"`
	Permissions     []string `json:"permissions"`
	CreatedUnixNano int64    `json:"created_unix_nano"`
	RevokedUnixNano int64    `json:"revoked_unix_nano,omitempty"`
}

type Command struct {
	SchemaVersion       uint32          `json:"schema_version"`
	Type                Type            `json:"type"`
	CommandID           string          `json:"command_id"`
	Namespace           string          `json:"namespace,omitempty"`
	Key                 []byte          `json:"key,omitempty"`
	Value               []byte          `json:"value,omitempty"`
	ContentType         string          `json:"content_type,omitempty"`
	Ops                 []Op            `json:"ops,omitempty"`
	Condition           CasCondition    `json:"condition,omitempty"`
	ExpectedValue       []byte          `json:"expected_value,omitempty"`
	ExpectedValueHash   string          `json:"expected_value_hash,omitempty"`
	ExpectedModRevision uint64          `json:"expected_mod_revision,omitempty"`
	TTLSeconds          int64           `json:"ttl_seconds,omitempty"`
	Delta               int64           `json:"delta,omitempty"`
	ExpireTargets       []ExpireTarget  `json:"expire_targets,omitempty"`
	NamespaceQuota      *NamespaceQuota `json:"namespace_quota,omitempty"`
	Force               bool            `json:"force,omitempty"`
	Token               *TokenPayload   `json:"token,omitempty"`
	RequestID           string          `json:"request_id,omitempty"`
	IdempotencyKey      string          `json:"idempotency_key,omitempty"`
	ClientIdentity      string          `json:"client_identity,omitempty"`
	Timestamp           int64           `json:"timestamp"`
}

func Encode(cmd *Command) ([]byte, error) {
	if cmd.SchemaVersion == 0 {
		cmd.SchemaVersion = SchemaVersion
	}
	data, err := json.Marshal(cmd)
	if err != nil {
		return nil, fmt.Errorf("command: encode: %w", err)
	}
	return data, nil
}

func Decode(data []byte) (*Command, error) {
	var cmd Command
	if err := json.Unmarshal(data, &cmd); err != nil {
		return nil, fmt.Errorf("command: decode: %w", err)
	}
	if cmd.SchemaVersion == 0 || cmd.SchemaVersion > SchemaVersion {
		return nil, fmt.Errorf("command: unsupported schema version %d", cmd.SchemaVersion)
	}
	return &cmd, nil
}

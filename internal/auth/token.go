package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	bolt "go.etcd.io/bbolt"

	"quorumkv/internal/common"
	"quorumkv/internal/storage"
)

type Permission string

const (
	PermRead             Permission = "read"
	PermWrite            Permission = "write"
	PermWatch            Permission = "watch"
	PermNamespaceAdmin   Permission = "namespace_admin"
	PermClusterInspect   Permission = "cluster_inspect"
	PermClusterAdmin     Permission = "cluster_admin"
	PermSnapshotAdmin    Permission = "snapshot_admin"
)

type Token struct {
	TokenID         string       `json:"token_id"`
	SecretHash      string       `json:"secret_hash"`
	Enabled         bool         `json:"enabled"`
	ExpiresUnixNano int64        `json:"expires_unix_nano,omitempty"`
	Namespaces      []string     `json:"namespaces"`
	Permissions     []Permission `json:"permissions"`
	CreatedUnixNano int64        `json:"created_unix_nano"`
	RevokedUnixNano int64        `json:"revoked_unix_nano,omitempty"`
}

func (t *Token) IsExpired(now time.Time) bool {
	return t.ExpiresUnixNano > 0 && now.UnixNano() >= t.ExpiresUnixNano
}

func (t *Token) IsRevoked() bool {
	return t.RevokedUnixNano > 0
}

func (t *Token) HasPermission(p Permission) bool {
	for _, perm := range t.Permissions {
		if perm == p {
			return true
		}
	}
	return false
}

func (t *Token) AllowsNamespace(ns string) bool {
	if len(t.Namespaces) == 0 {
		return true
	}
	for _, n := range t.Namespaces {
		if n == ns || n == "*" {
			return true
		}
	}
	return false
}

func GenerateSecret() (id string, secret string, hash string, err error) {
	idBytes := make([]byte, 12)
	if _, err = rand.Read(idBytes); err != nil {
		return "", "", "", fmt.Errorf("auth: generate token id: %w", err)
	}
	secretBytes := make([]byte, 32)
	if _, err = rand.Read(secretBytes); err != nil {
		return "", "", "", fmt.Errorf("auth: generate secret: %w", err)
	}
	id = hex.EncodeToString(idBytes)
	secret = base64.RawURLEncoding.EncodeToString(secretBytes)
	hash = HashSecret(secret)
	return id, secret, hash, nil
}

func HashSecret(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:])
}

func VerifySecret(hash, secret string) bool {
	computed := HashSecret(secret)
	return subtle.ConstantTimeCompare([]byte(hash), []byte(computed)) == 1
}

func FormatTokenValue(tokenID, secret string) string {
	return "qkv_" + tokenID + "_" + secret
}

func ParseTokenValue(value string) (tokenID, secret string, err error) {
	if len(value) < 5 || value[:4] != "qkv_" {
		return "", "", fmt.Errorf("%w: malformed token", common.ErrUnauthenticated)
	}
	rest := value[4:]
	for i := 0; i < len(rest); i++ {
		if rest[i] == '_' {
			return rest[:i], rest[i+1:], nil
		}
	}
	return "", "", fmt.Errorf("%w: malformed token", common.ErrUnauthenticated)
}

func encode(t *Token) ([]byte, error) {
	data, err := json.Marshal(t)
	if err != nil {
		return nil, fmt.Errorf("auth: encode token: %w", err)
	}
	return data, nil
}

func decode(data []byte) (*Token, error) {
	var t Token
	if err := json.Unmarshal(data, &t); err != nil {
		return nil, fmt.Errorf("auth: decode token: %w", err)
	}
	return &t, nil
}

func Upsert(tx *bolt.Tx, t *Token) error {
	data, err := encode(t)
	if err != nil {
		return err
	}
	return tx.Bucket(storage.BucketTokens).Put([]byte(t.TokenID), data)
}

func Get(tx *bolt.Tx, tokenID string) (*Token, error) {
	raw := tx.Bucket(storage.BucketTokens).Get([]byte(tokenID))
	if raw == nil {
		return nil, common.ErrNotFound
	}
	return decode(raw)
}

func List(tx *bolt.Tx) ([]*Token, error) {
	b := tx.Bucket(storage.BucketTokens)
	var out []*Token
	c := b.Cursor()
	for k, v := c.First(); k != nil; k, v = c.Next() {
		t, err := decode(v)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, nil
}

func Revoke(tx *bolt.Tx, tokenID string, now int64) error {
	t, err := Get(tx, tokenID)
	if err != nil {
		return err
	}
	t.Enabled = false
	t.RevokedUnixNano = now
	return Upsert(tx, t)
}

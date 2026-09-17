package auth

import (
	"context"
	"fmt"
	"time"

	bolt "go.etcd.io/bbolt"

	"quorumkv/internal/common"
)

type Identity struct {
	TokenID     string
	Permissions []Permission
	Namespaces  []string
}

type Authenticator struct {
	db      *bolt.DB
	enabled bool
}

func NewAuthenticator(db *bolt.DB, enabled bool) *Authenticator {
	return &Authenticator{db: db, enabled: enabled}
}

func (a *Authenticator) Enabled() bool {
	return a.enabled
}

func (a *Authenticator) Authenticate(ctx context.Context, tokenValue string) (*Identity, error) {
	if !a.enabled {
		return &Identity{TokenID: "anonymous", Permissions: []Permission{
			PermRead, PermWrite, PermWatch, PermNamespaceAdmin, PermClusterInspect, PermClusterAdmin, PermSnapshotAdmin,
		}}, nil
	}
	if tokenValue == "" {
		return nil, fmt.Errorf("%w: missing token", common.ErrUnauthenticated)
	}
	tokenID, secret, err := ParseTokenValue(tokenValue)
	if err != nil {
		return nil, err
	}
	var identity *Identity
	err = a.db.View(func(tx *bolt.Tx) error {
		t, err := Get(tx, tokenID)
		if err != nil {
			return fmt.Errorf("%w: unknown token", common.ErrUnauthenticated)
		}
		if !t.Enabled || t.IsRevoked() {
			return fmt.Errorf("%w: token revoked", common.ErrUnauthenticated)
		}
		if t.IsExpired(time.Now()) {
			return fmt.Errorf("%w: token expired", common.ErrUnauthenticated)
		}
		if !VerifySecret(t.SecretHash, secret) {
			return fmt.Errorf("%w: invalid token secret", common.ErrUnauthenticated)
		}
		identity = &Identity{TokenID: t.TokenID, Permissions: t.Permissions, Namespaces: t.Namespaces}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return identity, nil
}

func (id *Identity) Require(p Permission) error {
	for _, have := range id.Permissions {
		if have == p {
			return nil
		}
	}
	return fmt.Errorf("%w: missing permission %s", common.ErrPermissionDenied, p)
}

func (id *Identity) RequireNamespace(ns string) error {
	if len(id.Namespaces) == 0 {
		return nil
	}
	for _, n := range id.Namespaces {
		if n == ns || n == "*" {
			return nil
		}
	}
	return fmt.Errorf("%w: not authorized for namespace %s", common.ErrPermissionDenied, ns)
}

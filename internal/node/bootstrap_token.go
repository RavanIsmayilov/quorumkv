package node

import (
	"os"
	"time"

	bolt "go.etcd.io/bbolt"

	"quorumkv/internal/auth"
	"quorumkv/internal/command"
)

func (n *Node) maybeBootstrapAdminToken() {
	if !n.cfg.Auth.Enabled || n.cfg.Auth.BootstrapTokenFile == "" {
		return
	}
	if _, err := os.Stat(n.cfg.Auth.BootstrapTokenFile); err == nil {
		return
	}
	if err := n.raftNode.Barrier(n.cfg.RaftTimeouts.ApplyTimeout).Error(); err != nil {
		return
	}
	var empty bool
	_ = n.db.View(func(tx *bolt.Tx) error {
		tokens, err := auth.List(tx)
		if err != nil {
			return err
		}
		empty = len(tokens) == 0
		return nil
	})
	if !empty {
		return
	}
	tokenID, secret, hash, err := auth.GenerateSecret()
	if err != nil {
		n.logger.Error("failed to generate bootstrap token", "error_category", "auth")
		return
	}
	cmd := &command.Command{
		Type: command.TypeUpsertToken, Timestamp: time.Now().UnixNano(),
		Token: &command.TokenPayload{
			TokenID: tokenID, SecretHash: hash, Enabled: true,
			Namespaces: nil, Permissions: []string{
				string(auth.PermRead), string(auth.PermWrite), string(auth.PermWatch),
				string(auth.PermNamespaceAdmin), string(auth.PermClusterInspect),
				string(auth.PermClusterAdmin), string(auth.PermSnapshotAdmin),
			},
			CreatedUnixNano: time.Now().UnixNano(),
		},
	}
	if err := n.ApplyCommand(cmd); err != nil {
		n.logger.Error("failed to apply bootstrap token", "error_category", "raft_apply")
		return
	}
	value := auth.FormatTokenValue(tokenID, secret)
	if err := os.WriteFile(n.cfg.Auth.BootstrapTokenFile, []byte(value+"\n"), 0o600); err != nil {
		n.logger.Error("failed to write bootstrap token file", "error_category", "storage_write")
		return
	}
	n.logger.Info("bootstrap admin token created", "token_id", tokenID, "path", n.cfg.Auth.BootstrapTokenFile)
}

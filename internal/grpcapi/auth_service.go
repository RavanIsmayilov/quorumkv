package grpcapi

import (
	"context"

	bolt "go.etcd.io/bbolt"

	"quorumkv/internal/auth"
	"quorumkv/internal/command"
	"quorumkv/internal/grpcapi/pb"
	"quorumkv/internal/node"
)

type AuthServer struct {
	node *node.Node
}

func NewAuthServer(n *node.Node) *AuthServer {
	return &AuthServer{node: n}
}

func (s *AuthServer) CreateToken(ctx context.Context, req *pb.CreateTokenRequest) (*pb.CreateTokenResponse, error) {
	if _, err := requireIdentity(ctx, auth.PermClusterAdmin); err != nil {
		return nil, err
	}
	tokenID, secret, hash, err := auth.GenerateSecret()
	if err != nil {
		return nil, toStatus(err)
	}
	var expires int64
	if req.TTLSeconds > 0 {
		expires = nowNano() + req.TTLSeconds*1_000_000_000
	}
	cmd := &command.Command{
		Type: command.TypeUpsertToken, Timestamp: nowNano(),
		Token: &command.TokenPayload{
			TokenID: tokenID, SecretHash: hash, Enabled: true, ExpiresUnixNano: expires,
			Namespaces: req.Namespaces, Permissions: req.Permissions, CreatedUnixNano: nowNano(),
		},
	}
	if _, err := s.node.ApplyCommandResult(cmd); err != nil {
		return &pb.CreateTokenResponse{LeaderHint: leaderHint(s.node)}, toStatus(err)
	}
	return &pb.CreateTokenResponse{TokenID: tokenID, TokenValue: auth.FormatTokenValue(tokenID, secret)}, nil
}

func (s *AuthServer) ListTokens(ctx context.Context, req *pb.ListTokensRequest) (*pb.ListTokensResponse, error) {
	if _, err := requireIdentity(ctx, auth.PermClusterAdmin); err != nil {
		return nil, err
	}
	var tokens []*auth.Token
	err := s.node.DB().View(func(tx *bolt.Tx) error {
		var err error
		tokens, err = auth.List(tx)
		return err
	})
	if err != nil {
		return nil, toStatus(err)
	}
	resp := &pb.ListTokensResponse{}
	for _, t := range tokens {
		perms := make([]string, 0, len(t.Permissions))
		for _, p := range t.Permissions {
			perms = append(perms, string(p))
		}
		resp.Tokens = append(resp.Tokens, &pb.TokenInfo{
			TokenID: t.TokenID, Enabled: t.Enabled, ExpiresUnixNano: t.ExpiresUnixNano,
			Namespaces: t.Namespaces, Permissions: perms, CreatedUnixNano: t.CreatedUnixNano, RevokedUnixNano: t.RevokedUnixNano,
		})
	}
	return resp, nil
}

func (s *AuthServer) RevokeToken(ctx context.Context, req *pb.RevokeTokenRequest) (*pb.RevokeTokenResponse, error) {
	if _, err := requireIdentity(ctx, auth.PermClusterAdmin); err != nil {
		return nil, err
	}
	cmd := &command.Command{
		Type: command.TypeRevokeToken, Timestamp: nowNano(),
		Token: &command.TokenPayload{TokenID: req.TokenID},
	}
	if _, err := s.node.ApplyCommandResult(cmd); err != nil {
		return &pb.RevokeTokenResponse{LeaderHint: leaderHint(s.node)}, toStatus(err)
	}
	return &pb.RevokeTokenResponse{Revoked: true}, nil
}

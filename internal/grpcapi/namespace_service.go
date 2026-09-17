package grpcapi

import (
	"context"

	bolt "go.etcd.io/bbolt"

	"quorumkv/internal/auth"
	"quorumkv/internal/command"
	"quorumkv/internal/common"
	"quorumkv/internal/grpcapi/pb"
	"quorumkv/internal/namespace"
	"quorumkv/internal/node"
)

type NamespaceServer struct {
	node *node.Node
}

func NewNamespaceServer(n *node.Node) *NamespaceServer {
	return &NamespaceServer{node: n}
}

func namespaceInfoToPB(info *namespace.Info) *pb.NamespaceInfo {
	return &pb.NamespaceInfo{
		Name: info.Name,
		Quota: &pb.NamespaceQuota{
			MaxKeys: info.Quota.MaxKeys, MaxBytes: info.Quota.MaxBytes,
			MaxKeySize: info.Quota.MaxKeySize, MaxValueSize: info.Quota.MaxValueSize,
		},
		KeyCount: info.KeyCount, StoredBytes: info.StoredBytes, CreateRevision: info.CreateRevision,
	}
}

func (s *NamespaceServer) CreateNamespace(ctx context.Context, req *pb.CreateNamespaceRequest) (*pb.CreateNamespaceResponse, error) {
	identity := IdentityFromContext(ctx)
	if identity == nil {
		return nil, toStatus(common.ErrUnauthenticated)
	}
	if err := identity.Require(auth.PermNamespaceAdmin); err != nil {
		return nil, toStatus(err)
	}
	cmd := &command.Command{Type: command.TypeCreateNamespace, Namespace: req.Name, Timestamp: nowNano()}
	if req.Quota != nil {
		cmd.NamespaceQuota = &command.NamespaceQuota{
			MaxKeys: req.Quota.MaxKeys, MaxBytes: req.Quota.MaxBytes,
			MaxKeySize: req.Quota.MaxKeySize, MaxValueSize: req.Quota.MaxValueSize,
		}
	}
	if _, err := s.node.ApplyCommandResult(cmd); err != nil {
		return &pb.CreateNamespaceResponse{LeaderHint: leaderHint(s.node)}, toStatus(err)
	}
	var info *namespace.Info
	err := s.node.DB().View(func(tx *bolt.Tx) error {
		var err error
		info, err = namespace.Get(tx, req.Name)
		return err
	})
	if err != nil {
		return nil, toStatus(err)
	}
	return &pb.CreateNamespaceResponse{Info: namespaceInfoToPB(info)}, nil
}

func (s *NamespaceServer) GetNamespace(ctx context.Context, req *pb.GetNamespaceRequest) (*pb.GetNamespaceResponse, error) {
	identity := IdentityFromContext(ctx)
	if identity == nil {
		return nil, toStatus(common.ErrUnauthenticated)
	}
	var info *namespace.Info
	err := s.node.DB().View(func(tx *bolt.Tx) error {
		var err error
		info, err = namespace.Get(tx, req.Name)
		return err
	})
	if err != nil {
		return nil, toStatus(err)
	}
	return &pb.GetNamespaceResponse{Info: namespaceInfoToPB(info)}, nil
}

func (s *NamespaceServer) ListNamespaces(ctx context.Context, req *pb.ListNamespacesRequest) (*pb.ListNamespacesResponse, error) {
	identity := IdentityFromContext(ctx)
	if identity == nil {
		return nil, toStatus(common.ErrUnauthenticated)
	}
	var infos []*namespace.Info
	err := s.node.DB().View(func(tx *bolt.Tx) error {
		var err error
		infos, err = namespace.List(tx)
		return err
	})
	if err != nil {
		return nil, toStatus(err)
	}
	resp := &pb.ListNamespacesResponse{}
	for _, info := range infos {
		if identity.RequireNamespace(info.Name) != nil {
			continue
		}
		resp.Namespaces = append(resp.Namespaces, namespaceInfoToPB(info))
	}
	return resp, nil
}

func (s *NamespaceServer) DeleteNamespace(ctx context.Context, req *pb.DeleteNamespaceRequest) (*pb.DeleteNamespaceResponse, error) {
	identity := IdentityFromContext(ctx)
	if identity == nil {
		return nil, toStatus(common.ErrUnauthenticated)
	}
	if err := identity.Require(auth.PermNamespaceAdmin); err != nil {
		return nil, toStatus(err)
	}
	if !req.Confirm {
		return nil, toStatus(common.ErrInvalidArgument)
	}
	cmd := &command.Command{Type: command.TypeDeleteNamespace, Namespace: req.Name, Force: req.Force, Timestamp: nowNano()}
	if _, err := s.node.ApplyCommandResult(cmd); err != nil {
		return &pb.DeleteNamespaceResponse{LeaderHint: leaderHint(s.node)}, toStatus(err)
	}
	return &pb.DeleteNamespaceResponse{Deleted: true}, nil
}

func (s *NamespaceServer) NamespaceStats(ctx context.Context, req *pb.NamespaceStatsRequest) (*pb.NamespaceStatsResponse, error) {
	resp, err := s.GetNamespace(ctx, &pb.GetNamespaceRequest{Meta: req.Meta, Name: req.Name})
	if err != nil {
		return nil, err
	}
	return &pb.NamespaceStatsResponse{Info: resp.Info}, nil
}

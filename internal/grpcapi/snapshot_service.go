package grpcapi

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/hashicorp/raft"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"quorumkv/internal/auth"
	"quorumkv/internal/grpcapi/pb"
	"quorumkv/internal/node"
	"quorumkv/internal/snapshot"
)

type SnapshotServer struct {
	node *node.Node
}

func NewSnapshotServer(n *node.Node) *SnapshotServer {
	return &SnapshotServer{node: n}
}

func snapshotInfoToPB(info *snapshot.Info) *pb.SnapshotInfo {
	return &pb.SnapshotInfo{
		ID: info.ID, LastIndex: info.LastIndex, LastTerm: info.LastTerm, GlobalRevision: info.GlobalRevision,
		CreatedUnixNano: info.CreatedUnixNano, SizeBytes: info.SizeBytes, ChecksumSHA256: info.ChecksumSHA256,
		SchemaVersion: info.SchemaVersion,
	}
}

func (s *SnapshotServer) CreateSnapshot(ctx context.Context, req *pb.CreateSnapshotRequest) (*pb.CreateSnapshotResponse, error) {
	if _, err := requireIdentity(ctx, auth.PermSnapshotAdmin); err != nil {
		return nil, err
	}
	start := time.Now()
	future := s.node.Raft().Snapshot()
	if err := future.Error(); errors.Is(err, raft.ErrNothingNewToSnapshot) {
		return nil, status.Error(codes.FailedPrecondition, "nothing new to snapshot")
	} else if err != nil {
		return nil, toStatus(fmt.Errorf("snapshot: trigger: %w", err))
	}
	list, err := s.node.SnapshotManager().List()
	if err != nil || len(list) == 0 {
		return nil, toStatus(fmt.Errorf("snapshot: list after create: %w", err))
	}
	newest := list[0]
	info, err := s.node.SnapshotManager().IndexAfterCreate(newest.ID)
	if err != nil {
		return nil, toStatus(err)
	}
	if s.node.Metrics() != nil {
		s.node.Metrics().ObserveSnapshot(time.Since(start))
	}
	return &pb.CreateSnapshotResponse{Info: snapshotInfoToPB(info)}, nil
}

func (s *SnapshotServer) ListSnapshots(ctx context.Context, req *pb.ListSnapshotsRequest) (*pb.ListSnapshotsResponse, error) {
	if _, err := requireIdentity(ctx, auth.PermSnapshotAdmin); err != nil {
		return nil, err
	}
	list, err := s.node.SnapshotManager().List()
	if err != nil {
		return nil, toStatus(err)
	}
	resp := &pb.ListSnapshotsResponse{}
	for _, info := range list {
		resp.Snapshots = append(resp.Snapshots, snapshotInfoToPB(info))
	}
	return resp, nil
}

func (s *SnapshotServer) VerifySnapshot(ctx context.Context, req *pb.VerifySnapshotRequest) (*pb.VerifySnapshotResponse, error) {
	if _, err := requireIdentity(ctx, auth.PermSnapshotAdmin); err != nil {
		return nil, err
	}
	valid, detail, err := s.node.SnapshotManager().Verify(req.ID)
	if err != nil {
		return nil, toStatus(err)
	}
	return &pb.VerifySnapshotResponse{Valid: valid, Detail: detail}, nil
}

func (s *SnapshotServer) SnapshotStatus(ctx context.Context, req *pb.SnapshotStatusRequest) (*pb.SnapshotStatusResponse, error) {
	if _, err := requireIdentity(ctx, auth.PermSnapshotAdmin); err != nil {
		return nil, err
	}
	latest, err := s.node.SnapshotManager().Latest()
	if err != nil {
		return nil, toStatus(err)
	}
	resp := &pb.SnapshotStatusResponse{
		Threshold:       int64(s.node.Config().Snapshot.Threshold),
		IntervalSeconds: int64(s.node.Config().Snapshot.Interval.Seconds()),
		RetentionCount:  int32(s.node.Config().Snapshot.RetentionCount),
	}
	if latest != nil {
		resp.LastCompleted = snapshotInfoToPB(latest)
	}
	return resp, nil
}

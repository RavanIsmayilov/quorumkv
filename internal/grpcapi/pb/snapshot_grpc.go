package pb

import (
	"context"

	"google.golang.org/grpc"
)

type SnapshotServiceServer interface {
	CreateSnapshot(context.Context, *CreateSnapshotRequest) (*CreateSnapshotResponse, error)
	ListSnapshots(context.Context, *ListSnapshotsRequest) (*ListSnapshotsResponse, error)
	VerifySnapshot(context.Context, *VerifySnapshotRequest) (*VerifySnapshotResponse, error)
	SnapshotStatus(context.Context, *SnapshotStatusRequest) (*SnapshotStatusResponse, error)
}

func RegisterSnapshotServiceServer(s grpc.ServiceRegistrar, srv SnapshotServiceServer) {
	s.RegisterService(&snapshotServiceServiceDesc, srv)
}

var snapshotServiceServiceDesc = grpc.ServiceDesc{
	ServiceName: "quorumkv.v1.SnapshotService",
	HandlerType: (*SnapshotServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{MethodName: "CreateSnapshot", Handler: func(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
			req := new(CreateSnapshotRequest)
			if err := dec(req); err != nil {
				return nil, err
			}
			if interceptor == nil {
				return srv.(SnapshotServiceServer).CreateSnapshot(ctx, req)
			}
			info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/quorumkv.v1.SnapshotService/CreateSnapshot"}
			return interceptor(ctx, req, info, func(ctx context.Context, req any) (any, error) {
				return srv.(SnapshotServiceServer).CreateSnapshot(ctx, req.(*CreateSnapshotRequest))
			})
		}},
		{MethodName: "ListSnapshots", Handler: func(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
			req := new(ListSnapshotsRequest)
			if err := dec(req); err != nil {
				return nil, err
			}
			if interceptor == nil {
				return srv.(SnapshotServiceServer).ListSnapshots(ctx, req)
			}
			info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/quorumkv.v1.SnapshotService/ListSnapshots"}
			return interceptor(ctx, req, info, func(ctx context.Context, req any) (any, error) {
				return srv.(SnapshotServiceServer).ListSnapshots(ctx, req.(*ListSnapshotsRequest))
			})
		}},
		{MethodName: "VerifySnapshot", Handler: func(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
			req := new(VerifySnapshotRequest)
			if err := dec(req); err != nil {
				return nil, err
			}
			if interceptor == nil {
				return srv.(SnapshotServiceServer).VerifySnapshot(ctx, req)
			}
			info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/quorumkv.v1.SnapshotService/VerifySnapshot"}
			return interceptor(ctx, req, info, func(ctx context.Context, req any) (any, error) {
				return srv.(SnapshotServiceServer).VerifySnapshot(ctx, req.(*VerifySnapshotRequest))
			})
		}},
		{MethodName: "SnapshotStatus", Handler: func(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
			req := new(SnapshotStatusRequest)
			if err := dec(req); err != nil {
				return nil, err
			}
			if interceptor == nil {
				return srv.(SnapshotServiceServer).SnapshotStatus(ctx, req)
			}
			info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/quorumkv.v1.SnapshotService/SnapshotStatus"}
			return interceptor(ctx, req, info, func(ctx context.Context, req any) (any, error) {
				return srv.(SnapshotServiceServer).SnapshotStatus(ctx, req.(*SnapshotStatusRequest))
			})
		}},
	},
}

type SnapshotServiceClient interface {
	CreateSnapshot(ctx context.Context, in *CreateSnapshotRequest, opts ...grpc.CallOption) (*CreateSnapshotResponse, error)
	ListSnapshots(ctx context.Context, in *ListSnapshotsRequest, opts ...grpc.CallOption) (*ListSnapshotsResponse, error)
	VerifySnapshot(ctx context.Context, in *VerifySnapshotRequest, opts ...grpc.CallOption) (*VerifySnapshotResponse, error)
	SnapshotStatus(ctx context.Context, in *SnapshotStatusRequest, opts ...grpc.CallOption) (*SnapshotStatusResponse, error)
}

type snapshotServiceClient struct {
	cc grpc.ClientConnInterface
}

func NewSnapshotServiceClient(cc grpc.ClientConnInterface) SnapshotServiceClient {
	return &snapshotServiceClient{cc}
}

func (c *snapshotServiceClient) CreateSnapshot(ctx context.Context, in *CreateSnapshotRequest, opts ...grpc.CallOption) (*CreateSnapshotResponse, error) {
	out := new(CreateSnapshotResponse)
	if err := c.cc.Invoke(ctx, "/quorumkv.v1.SnapshotService/CreateSnapshot", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *snapshotServiceClient) ListSnapshots(ctx context.Context, in *ListSnapshotsRequest, opts ...grpc.CallOption) (*ListSnapshotsResponse, error) {
	out := new(ListSnapshotsResponse)
	if err := c.cc.Invoke(ctx, "/quorumkv.v1.SnapshotService/ListSnapshots", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *snapshotServiceClient) VerifySnapshot(ctx context.Context, in *VerifySnapshotRequest, opts ...grpc.CallOption) (*VerifySnapshotResponse, error) {
	out := new(VerifySnapshotResponse)
	if err := c.cc.Invoke(ctx, "/quorumkv.v1.SnapshotService/VerifySnapshot", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *snapshotServiceClient) SnapshotStatus(ctx context.Context, in *SnapshotStatusRequest, opts ...grpc.CallOption) (*SnapshotStatusResponse, error) {
	out := new(SnapshotStatusResponse)
	if err := c.cc.Invoke(ctx, "/quorumkv.v1.SnapshotService/SnapshotStatus", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}

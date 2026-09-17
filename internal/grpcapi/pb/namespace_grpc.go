package pb

import (
	"context"

	"google.golang.org/grpc"
)

type NamespaceServiceServer interface {
	CreateNamespace(context.Context, *CreateNamespaceRequest) (*CreateNamespaceResponse, error)
	GetNamespace(context.Context, *GetNamespaceRequest) (*GetNamespaceResponse, error)
	ListNamespaces(context.Context, *ListNamespacesRequest) (*ListNamespacesResponse, error)
	DeleteNamespace(context.Context, *DeleteNamespaceRequest) (*DeleteNamespaceResponse, error)
	NamespaceStats(context.Context, *NamespaceStatsRequest) (*NamespaceStatsResponse, error)
}

func RegisterNamespaceServiceServer(s grpc.ServiceRegistrar, srv NamespaceServiceServer) {
	s.RegisterService(&namespaceServiceServiceDesc, srv)
}

var namespaceServiceServiceDesc = grpc.ServiceDesc{
	ServiceName: "quorumkv.v1.NamespaceService",
	HandlerType: (*NamespaceServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{MethodName: "CreateNamespace", Handler: func(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
			req := new(CreateNamespaceRequest)
			if err := dec(req); err != nil {
				return nil, err
			}
			if interceptor == nil {
				return srv.(NamespaceServiceServer).CreateNamespace(ctx, req)
			}
			info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/quorumkv.v1.NamespaceService/CreateNamespace"}
			return interceptor(ctx, req, info, func(ctx context.Context, req any) (any, error) {
				return srv.(NamespaceServiceServer).CreateNamespace(ctx, req.(*CreateNamespaceRequest))
			})
		}},
		{MethodName: "GetNamespace", Handler: func(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
			req := new(GetNamespaceRequest)
			if err := dec(req); err != nil {
				return nil, err
			}
			if interceptor == nil {
				return srv.(NamespaceServiceServer).GetNamespace(ctx, req)
			}
			info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/quorumkv.v1.NamespaceService/GetNamespace"}
			return interceptor(ctx, req, info, func(ctx context.Context, req any) (any, error) {
				return srv.(NamespaceServiceServer).GetNamespace(ctx, req.(*GetNamespaceRequest))
			})
		}},
		{MethodName: "ListNamespaces", Handler: func(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
			req := new(ListNamespacesRequest)
			if err := dec(req); err != nil {
				return nil, err
			}
			if interceptor == nil {
				return srv.(NamespaceServiceServer).ListNamespaces(ctx, req)
			}
			info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/quorumkv.v1.NamespaceService/ListNamespaces"}
			return interceptor(ctx, req, info, func(ctx context.Context, req any) (any, error) {
				return srv.(NamespaceServiceServer).ListNamespaces(ctx, req.(*ListNamespacesRequest))
			})
		}},
		{MethodName: "DeleteNamespace", Handler: func(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
			req := new(DeleteNamespaceRequest)
			if err := dec(req); err != nil {
				return nil, err
			}
			if interceptor == nil {
				return srv.(NamespaceServiceServer).DeleteNamespace(ctx, req)
			}
			info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/quorumkv.v1.NamespaceService/DeleteNamespace"}
			return interceptor(ctx, req, info, func(ctx context.Context, req any) (any, error) {
				return srv.(NamespaceServiceServer).DeleteNamespace(ctx, req.(*DeleteNamespaceRequest))
			})
		}},
		{MethodName: "NamespaceStats", Handler: func(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
			req := new(NamespaceStatsRequest)
			if err := dec(req); err != nil {
				return nil, err
			}
			if interceptor == nil {
				return srv.(NamespaceServiceServer).NamespaceStats(ctx, req)
			}
			info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/quorumkv.v1.NamespaceService/NamespaceStats"}
			return interceptor(ctx, req, info, func(ctx context.Context, req any) (any, error) {
				return srv.(NamespaceServiceServer).NamespaceStats(ctx, req.(*NamespaceStatsRequest))
			})
		}},
	},
}

type NamespaceServiceClient interface {
	CreateNamespace(ctx context.Context, in *CreateNamespaceRequest, opts ...grpc.CallOption) (*CreateNamespaceResponse, error)
	GetNamespace(ctx context.Context, in *GetNamespaceRequest, opts ...grpc.CallOption) (*GetNamespaceResponse, error)
	ListNamespaces(ctx context.Context, in *ListNamespacesRequest, opts ...grpc.CallOption) (*ListNamespacesResponse, error)
	DeleteNamespace(ctx context.Context, in *DeleteNamespaceRequest, opts ...grpc.CallOption) (*DeleteNamespaceResponse, error)
	NamespaceStats(ctx context.Context, in *NamespaceStatsRequest, opts ...grpc.CallOption) (*NamespaceStatsResponse, error)
}

type namespaceServiceClient struct {
	cc grpc.ClientConnInterface
}

func NewNamespaceServiceClient(cc grpc.ClientConnInterface) NamespaceServiceClient {
	return &namespaceServiceClient{cc}
}

func (c *namespaceServiceClient) CreateNamespace(ctx context.Context, in *CreateNamespaceRequest, opts ...grpc.CallOption) (*CreateNamespaceResponse, error) {
	out := new(CreateNamespaceResponse)
	if err := c.cc.Invoke(ctx, "/quorumkv.v1.NamespaceService/CreateNamespace", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *namespaceServiceClient) GetNamespace(ctx context.Context, in *GetNamespaceRequest, opts ...grpc.CallOption) (*GetNamespaceResponse, error) {
	out := new(GetNamespaceResponse)
	if err := c.cc.Invoke(ctx, "/quorumkv.v1.NamespaceService/GetNamespace", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *namespaceServiceClient) ListNamespaces(ctx context.Context, in *ListNamespacesRequest, opts ...grpc.CallOption) (*ListNamespacesResponse, error) {
	out := new(ListNamespacesResponse)
	if err := c.cc.Invoke(ctx, "/quorumkv.v1.NamespaceService/ListNamespaces", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *namespaceServiceClient) DeleteNamespace(ctx context.Context, in *DeleteNamespaceRequest, opts ...grpc.CallOption) (*DeleteNamespaceResponse, error) {
	out := new(DeleteNamespaceResponse)
	if err := c.cc.Invoke(ctx, "/quorumkv.v1.NamespaceService/DeleteNamespace", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *namespaceServiceClient) NamespaceStats(ctx context.Context, in *NamespaceStatsRequest, opts ...grpc.CallOption) (*NamespaceStatsResponse, error) {
	out := new(NamespaceStatsResponse)
	if err := c.cc.Invoke(ctx, "/quorumkv.v1.NamespaceService/NamespaceStats", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}

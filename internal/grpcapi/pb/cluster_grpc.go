package pb

import (
	"context"

	"google.golang.org/grpc"
)

type ClusterServiceServer interface {
	ClusterStatus(context.Context, *ClusterStatusRequest) (*ClusterStatusResponse, error)
	NodeStatus(context.Context, *NodeStatusRequest) (*NodeStatusResponse, error)
	LogTail(context.Context, *LogTailRequest) (*LogTailResponse, error)
	AddNode(context.Context, *AddNodeRequest) (*AddNodeResponse, error)
	PromoteNode(context.Context, *PromoteNodeRequest) (*PromoteNodeResponse, error)
	DemoteNode(context.Context, *DemoteNodeRequest) (*DemoteNodeResponse, error)
	RemoveNode(context.Context, *RemoveNodeRequest) (*RemoveNodeResponse, error)
	TransferLeadership(context.Context, *TransferLeadershipRequest) (*TransferLeadershipResponse, error)
}

func RegisterClusterServiceServer(s grpc.ServiceRegistrar, srv ClusterServiceServer) {
	s.RegisterService(&clusterServiceServiceDesc, srv)
}

var clusterServiceServiceDesc = grpc.ServiceDesc{
	ServiceName: "quorumkv.v1.ClusterService",
	HandlerType: (*ClusterServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{MethodName: "ClusterStatus", Handler: func(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
			req := new(ClusterStatusRequest)
			if err := dec(req); err != nil {
				return nil, err
			}
			if interceptor == nil {
				return srv.(ClusterServiceServer).ClusterStatus(ctx, req)
			}
			info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/quorumkv.v1.ClusterService/ClusterStatus"}
			return interceptor(ctx, req, info, func(ctx context.Context, req any) (any, error) {
				return srv.(ClusterServiceServer).ClusterStatus(ctx, req.(*ClusterStatusRequest))
			})
		}},
		{MethodName: "NodeStatus", Handler: func(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
			req := new(NodeStatusRequest)
			if err := dec(req); err != nil {
				return nil, err
			}
			if interceptor == nil {
				return srv.(ClusterServiceServer).NodeStatus(ctx, req)
			}
			info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/quorumkv.v1.ClusterService/NodeStatus"}
			return interceptor(ctx, req, info, func(ctx context.Context, req any) (any, error) {
				return srv.(ClusterServiceServer).NodeStatus(ctx, req.(*NodeStatusRequest))
			})
		}},
		{MethodName: "LogTail", Handler: func(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
			req := new(LogTailRequest)
			if err := dec(req); err != nil {
				return nil, err
			}
			if interceptor == nil {
				return srv.(ClusterServiceServer).LogTail(ctx, req)
			}
			info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/quorumkv.v1.ClusterService/LogTail"}
			return interceptor(ctx, req, info, func(ctx context.Context, req any) (any, error) {
				return srv.(ClusterServiceServer).LogTail(ctx, req.(*LogTailRequest))
			})
		}},
		{MethodName: "AddNode", Handler: func(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
			req := new(AddNodeRequest)
			if err := dec(req); err != nil {
				return nil, err
			}
			if interceptor == nil {
				return srv.(ClusterServiceServer).AddNode(ctx, req)
			}
			info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/quorumkv.v1.ClusterService/AddNode"}
			return interceptor(ctx, req, info, func(ctx context.Context, req any) (any, error) {
				return srv.(ClusterServiceServer).AddNode(ctx, req.(*AddNodeRequest))
			})
		}},
		{MethodName: "PromoteNode", Handler: func(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
			req := new(PromoteNodeRequest)
			if err := dec(req); err != nil {
				return nil, err
			}
			if interceptor == nil {
				return srv.(ClusterServiceServer).PromoteNode(ctx, req)
			}
			info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/quorumkv.v1.ClusterService/PromoteNode"}
			return interceptor(ctx, req, info, func(ctx context.Context, req any) (any, error) {
				return srv.(ClusterServiceServer).PromoteNode(ctx, req.(*PromoteNodeRequest))
			})
		}},
		{MethodName: "DemoteNode", Handler: func(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
			req := new(DemoteNodeRequest)
			if err := dec(req); err != nil {
				return nil, err
			}
			if interceptor == nil {
				return srv.(ClusterServiceServer).DemoteNode(ctx, req)
			}
			info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/quorumkv.v1.ClusterService/DemoteNode"}
			return interceptor(ctx, req, info, func(ctx context.Context, req any) (any, error) {
				return srv.(ClusterServiceServer).DemoteNode(ctx, req.(*DemoteNodeRequest))
			})
		}},
		{MethodName: "RemoveNode", Handler: func(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
			req := new(RemoveNodeRequest)
			if err := dec(req); err != nil {
				return nil, err
			}
			if interceptor == nil {
				return srv.(ClusterServiceServer).RemoveNode(ctx, req)
			}
			info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/quorumkv.v1.ClusterService/RemoveNode"}
			return interceptor(ctx, req, info, func(ctx context.Context, req any) (any, error) {
				return srv.(ClusterServiceServer).RemoveNode(ctx, req.(*RemoveNodeRequest))
			})
		}},
		{MethodName: "TransferLeadership", Handler: func(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
			req := new(TransferLeadershipRequest)
			if err := dec(req); err != nil {
				return nil, err
			}
			if interceptor == nil {
				return srv.(ClusterServiceServer).TransferLeadership(ctx, req)
			}
			info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/quorumkv.v1.ClusterService/TransferLeadership"}
			return interceptor(ctx, req, info, func(ctx context.Context, req any) (any, error) {
				return srv.(ClusterServiceServer).TransferLeadership(ctx, req.(*TransferLeadershipRequest))
			})
		}},
	},
}

type ClusterServiceClient interface {
	ClusterStatus(ctx context.Context, in *ClusterStatusRequest, opts ...grpc.CallOption) (*ClusterStatusResponse, error)
	NodeStatus(ctx context.Context, in *NodeStatusRequest, opts ...grpc.CallOption) (*NodeStatusResponse, error)
	LogTail(ctx context.Context, in *LogTailRequest, opts ...grpc.CallOption) (*LogTailResponse, error)
	AddNode(ctx context.Context, in *AddNodeRequest, opts ...grpc.CallOption) (*AddNodeResponse, error)
	PromoteNode(ctx context.Context, in *PromoteNodeRequest, opts ...grpc.CallOption) (*PromoteNodeResponse, error)
	DemoteNode(ctx context.Context, in *DemoteNodeRequest, opts ...grpc.CallOption) (*DemoteNodeResponse, error)
	RemoveNode(ctx context.Context, in *RemoveNodeRequest, opts ...grpc.CallOption) (*RemoveNodeResponse, error)
	TransferLeadership(ctx context.Context, in *TransferLeadershipRequest, opts ...grpc.CallOption) (*TransferLeadershipResponse, error)
}

type clusterServiceClient struct {
	cc grpc.ClientConnInterface
}

func NewClusterServiceClient(cc grpc.ClientConnInterface) ClusterServiceClient {
	return &clusterServiceClient{cc}
}

func (c *clusterServiceClient) ClusterStatus(ctx context.Context, in *ClusterStatusRequest, opts ...grpc.CallOption) (*ClusterStatusResponse, error) {
	out := new(ClusterStatusResponse)
	if err := c.cc.Invoke(ctx, "/quorumkv.v1.ClusterService/ClusterStatus", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *clusterServiceClient) NodeStatus(ctx context.Context, in *NodeStatusRequest, opts ...grpc.CallOption) (*NodeStatusResponse, error) {
	out := new(NodeStatusResponse)
	if err := c.cc.Invoke(ctx, "/quorumkv.v1.ClusterService/NodeStatus", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *clusterServiceClient) LogTail(ctx context.Context, in *LogTailRequest, opts ...grpc.CallOption) (*LogTailResponse, error) {
	out := new(LogTailResponse)
	if err := c.cc.Invoke(ctx, "/quorumkv.v1.ClusterService/LogTail", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *clusterServiceClient) AddNode(ctx context.Context, in *AddNodeRequest, opts ...grpc.CallOption) (*AddNodeResponse, error) {
	out := new(AddNodeResponse)
	if err := c.cc.Invoke(ctx, "/quorumkv.v1.ClusterService/AddNode", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *clusterServiceClient) PromoteNode(ctx context.Context, in *PromoteNodeRequest, opts ...grpc.CallOption) (*PromoteNodeResponse, error) {
	out := new(PromoteNodeResponse)
	if err := c.cc.Invoke(ctx, "/quorumkv.v1.ClusterService/PromoteNode", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *clusterServiceClient) DemoteNode(ctx context.Context, in *DemoteNodeRequest, opts ...grpc.CallOption) (*DemoteNodeResponse, error) {
	out := new(DemoteNodeResponse)
	if err := c.cc.Invoke(ctx, "/quorumkv.v1.ClusterService/DemoteNode", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *clusterServiceClient) RemoveNode(ctx context.Context, in *RemoveNodeRequest, opts ...grpc.CallOption) (*RemoveNodeResponse, error) {
	out := new(RemoveNodeResponse)
	if err := c.cc.Invoke(ctx, "/quorumkv.v1.ClusterService/RemoveNode", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *clusterServiceClient) TransferLeadership(ctx context.Context, in *TransferLeadershipRequest, opts ...grpc.CallOption) (*TransferLeadershipResponse, error) {
	out := new(TransferLeadershipResponse)
	if err := c.cc.Invoke(ctx, "/quorumkv.v1.ClusterService/TransferLeadership", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}

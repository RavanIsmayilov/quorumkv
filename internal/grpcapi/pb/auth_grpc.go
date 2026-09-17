package pb

import (
	"context"

	"google.golang.org/grpc"
)

type AuthServiceServer interface {
	CreateToken(context.Context, *CreateTokenRequest) (*CreateTokenResponse, error)
	ListTokens(context.Context, *ListTokensRequest) (*ListTokensResponse, error)
	RevokeToken(context.Context, *RevokeTokenRequest) (*RevokeTokenResponse, error)
}

func RegisterAuthServiceServer(s grpc.ServiceRegistrar, srv AuthServiceServer) {
	s.RegisterService(&authServiceServiceDesc, srv)
}

var authServiceServiceDesc = grpc.ServiceDesc{
	ServiceName: "quorumkv.v1.AuthService",
	HandlerType: (*AuthServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{MethodName: "CreateToken", Handler: func(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
			req := new(CreateTokenRequest)
			if err := dec(req); err != nil {
				return nil, err
			}
			if interceptor == nil {
				return srv.(AuthServiceServer).CreateToken(ctx, req)
			}
			info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/quorumkv.v1.AuthService/CreateToken"}
			return interceptor(ctx, req, info, func(ctx context.Context, req any) (any, error) {
				return srv.(AuthServiceServer).CreateToken(ctx, req.(*CreateTokenRequest))
			})
		}},
		{MethodName: "ListTokens", Handler: func(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
			req := new(ListTokensRequest)
			if err := dec(req); err != nil {
				return nil, err
			}
			if interceptor == nil {
				return srv.(AuthServiceServer).ListTokens(ctx, req)
			}
			info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/quorumkv.v1.AuthService/ListTokens"}
			return interceptor(ctx, req, info, func(ctx context.Context, req any) (any, error) {
				return srv.(AuthServiceServer).ListTokens(ctx, req.(*ListTokensRequest))
			})
		}},
		{MethodName: "RevokeToken", Handler: func(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
			req := new(RevokeTokenRequest)
			if err := dec(req); err != nil {
				return nil, err
			}
			if interceptor == nil {
				return srv.(AuthServiceServer).RevokeToken(ctx, req)
			}
			info := &grpc.UnaryServerInfo{Server: srv, FullMethod: "/quorumkv.v1.AuthService/RevokeToken"}
			return interceptor(ctx, req, info, func(ctx context.Context, req any) (any, error) {
				return srv.(AuthServiceServer).RevokeToken(ctx, req.(*RevokeTokenRequest))
			})
		}},
	},
}

type AuthServiceClient interface {
	CreateToken(ctx context.Context, in *CreateTokenRequest, opts ...grpc.CallOption) (*CreateTokenResponse, error)
	ListTokens(ctx context.Context, in *ListTokensRequest, opts ...grpc.CallOption) (*ListTokensResponse, error)
	RevokeToken(ctx context.Context, in *RevokeTokenRequest, opts ...grpc.CallOption) (*RevokeTokenResponse, error)
}

type authServiceClient struct {
	cc grpc.ClientConnInterface
}

func NewAuthServiceClient(cc grpc.ClientConnInterface) AuthServiceClient {
	return &authServiceClient{cc}
}

func (c *authServiceClient) CreateToken(ctx context.Context, in *CreateTokenRequest, opts ...grpc.CallOption) (*CreateTokenResponse, error) {
	out := new(CreateTokenResponse)
	if err := c.cc.Invoke(ctx, "/quorumkv.v1.AuthService/CreateToken", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *authServiceClient) ListTokens(ctx context.Context, in *ListTokensRequest, opts ...grpc.CallOption) (*ListTokensResponse, error) {
	out := new(ListTokensResponse)
	if err := c.cc.Invoke(ctx, "/quorumkv.v1.AuthService/ListTokens", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *authServiceClient) RevokeToken(ctx context.Context, in *RevokeTokenRequest, opts ...grpc.CallOption) (*RevokeTokenResponse, error) {
	out := new(RevokeTokenResponse)
	if err := c.cc.Invoke(ctx, "/quorumkv.v1.AuthService/RevokeToken", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}

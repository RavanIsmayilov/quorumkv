package grpcapi

import (
	"fmt"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"

	"quorumkv/internal/grpcapi/pb"
	"quorumkv/internal/node"
	"quorumkv/internal/transport"
)

func BuildClientServer(n *node.Node) (*grpc.Server, error) {
	creds, err := transport.ServerCredentials(n.Config().ClientTLS)
	if err != nil {
		return nil, fmt.Errorf("grpcapi: client tls: %w", err)
	}
	opts := []grpc.ServerOption{
		grpc.ForceServerCodec(pb.Codec{}),
		grpc.ChainUnaryInterceptor(RequestIDUnaryInterceptor(), LoggingUnaryInterceptor(n.Logger()), AuthUnaryInterceptor(n.Auth())),
		grpc.ChainStreamInterceptor(RequestIDStreamInterceptor(), AuthStreamInterceptor(n.Auth())),
		grpc.MaxRecvMsgSize(n.Config().MaxMessageSize),
		grpc.MaxSendMsgSize(n.Config().MaxMessageSize),
	}
	if creds != nil {
		opts = append(opts, grpc.Creds(creds))
	}
	server := grpc.NewServer(opts...)
	pb.RegisterKeyValueServiceServer(server, NewKVServer(n))
	pb.RegisterNamespaceServiceServer(server, NewNamespaceServer(n))
	registerHealthAndReflection(server, n)
	return server, nil
}

func BuildAdminServer(n *node.Node) (*grpc.Server, error) {
	creds, err := transport.ServerCredentials(n.Config().AdminTLS)
	if err != nil {
		return nil, fmt.Errorf("grpcapi: admin tls: %w", err)
	}
	opts := []grpc.ServerOption{
		grpc.ForceServerCodec(pb.Codec{}),
		grpc.ChainUnaryInterceptor(RequestIDUnaryInterceptor(), LoggingUnaryInterceptor(n.Logger()), AuthUnaryInterceptor(n.Auth())),
		grpc.MaxRecvMsgSize(n.Config().MaxMessageSize),
		grpc.MaxSendMsgSize(n.Config().MaxMessageSize),
	}
	if creds != nil {
		opts = append(opts, grpc.Creds(creds))
	}
	server := grpc.NewServer(opts...)
	pb.RegisterClusterServiceServer(server, NewClusterServer(n))
	pb.RegisterSnapshotServiceServer(server, NewSnapshotServer(n))
	pb.RegisterAuthServiceServer(server, NewAuthServer(n))
	registerHealthAndReflection(server, n)
	return server, nil
}

func registerHealthAndReflection(server *grpc.Server, n *node.Node) {
	healthServer := health.NewServer()
	healthServer.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	healthpb.RegisterHealthServer(server, healthServer)
	if n.Config().ReflectionEnabled {
		reflection.Register(server)
	}
}

func Listen(address string) (net.Listener, error) {
	lis, err := net.Listen("tcp", address)
	if err != nil {
		return nil, fmt.Errorf("grpcapi: listen %s: %w", address, err)
	}
	return lis, nil
}

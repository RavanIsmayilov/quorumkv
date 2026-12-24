package grpcapi

import (
	"context"
	"log/slog"
	"path"
	"strings"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"quorumkv/internal/auth"
	"quorumkv/internal/metrics"
)

type contextKey int

const (
	ctxKeyIdentity contextKey = iota
	ctxKeyRequestID
)

func IdentityFromContext(ctx context.Context) *auth.Identity {
	id, _ := ctx.Value(ctxKeyIdentity).(*auth.Identity)
	return id
}

func RequestIDFromContext(ctx context.Context) string {
	id, _ := ctx.Value(ctxKeyRequestID).(string)
	return id
}

func extractToken(ctx context.Context) string {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return ""
	}
	values := md.Get("authorization")
	if len(values) == 0 {
		return ""
	}
	return strings.TrimPrefix(values[0], "Bearer ")
}

func AuthUnaryInterceptor(authenticator *auth.Authenticator) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		identity, err := authenticator.Authenticate(ctx, extractToken(ctx))
		if err != nil {
			return nil, status.Error(codes.Unauthenticated, err.Error())
		}
		ctx = context.WithValue(ctx, ctxKeyIdentity, identity)
		return handler(ctx, req)
	}
}

func AuthStreamInterceptor(authenticator *auth.Authenticator) grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		identity, err := authenticator.Authenticate(ss.Context(), extractToken(ss.Context()))
		if err != nil {
			return status.Error(codes.Unauthenticated, err.Error())
		}
		wrapped := &identityServerStream{ServerStream: ss, ctx: context.WithValue(ss.Context(), ctxKeyIdentity, identity)}
		return handler(srv, wrapped)
	}
}

type identityServerStream struct {
	grpc.ServerStream
	ctx context.Context
}

func (s *identityServerStream) Context() context.Context {
	return s.ctx
}

func RequestIDUnaryInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		ctx = context.WithValue(ctx, ctxKeyRequestID, newRequestID())
		return handler(ctx, req)
	}
}

func RequestIDStreamInterceptor() grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		wrapped := &identityServerStream{ServerStream: ss, ctx: context.WithValue(ss.Context(), ctxKeyRequestID, newRequestID())}
		return handler(srv, wrapped)
	}
}

func newRequestID() string {
	return uuid.NewString()
}

func LoggingUnaryInterceptor(logger *slog.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		start := time.Now()
		resp, err := handler(ctx, req)
		category := "none"
		if err != nil {
			category = status.Code(err).String()
		}
		logger.Info("grpc request",
			"operation", info.FullMethod,
			"request_id", RequestIDFromContext(ctx),
			"duration_ms", time.Since(start).Milliseconds(),
			"error_category", category,
		)
		return resp, err
	}
}

func MetricsUnaryInterceptor(m *metrics.Metrics) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		start := time.Now()
		resp, err := handler(ctx, req)
		if m != nil {
			m.ObserveOperation(path.Base(info.FullMethod), time.Since(start))
		}
		return resp, err
	}
}

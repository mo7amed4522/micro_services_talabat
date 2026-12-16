package interceptor

import (
	"context"
	"runtime/debug"
	"strings"
	"time"

	"talabat/common/authorization"
	commonjwt "talabat/common/jwt"

	"github.com/casbin/casbin/v2"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func Casbin(enforcer *casbin.Enforcer, publicMethods ...string) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		if containsMethod(publicMethods, info.FullMethod) {
			if permission, mapped := authorization.ResolveGRPC(info.FullMethod); mapped && authorization.IsMutation(permission.Action) {
				return nil, status.Error(codes.PermissionDenied, "mutation RPC cannot be public")
			}
			return handler(ctx, req)
		}
		if enforcer == nil {
			return nil, status.Error(codes.Unavailable, "authorization is not configured")
		}
		claims, ok := commonjwt.ClaimsFromContext(ctx)
		if !ok || claims.Role == "" || claims.RegisteredClaims.Subject == "" {
			return nil, status.Error(codes.PermissionDenied, "missing principal role")
		}
		permission, ok := authorization.ResolveGRPC(info.FullMethod)
		if !ok {
			return nil, status.Error(codes.PermissionDenied, "RPC has no configured permission mapping")
		}
		allowed, err := enforcer.Enforce(claims.Role, permission.Resource, string(permission.Action))
		if err != nil {
			return nil, status.Error(codes.Internal, "authorization policy evaluation failed")
		}
		if !allowed {
			return nil, status.Error(codes.PermissionDenied, "forbidden")
		}
		return handler(ctx, req)
	}
}

func Recovery(logger *zap.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		defer func() {
			if recovered := recover(); recovered != nil {
				if logger != nil {
					logger.Error("gRPC panic recovered", zap.String("method", info.FullMethod), zap.Any("panic", recovered), zap.ByteString("stack", debug.Stack()))
				}
				err = status.Error(codes.Internal, "internal server error")
			}
		}()
		return handler(ctx, req)
	}
}

func Logger(logger *zap.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		start := time.Now()
		resp, err = handler(ctx, req)
		code := status.Code(err)
		if logger != nil {
			logger.Info("gRPC request",
				zap.String("method", info.FullMethod),
				zap.String("code", code.String()),
				zap.Duration("latency", time.Since(start)),
			)
		}
		return resp, err
	}
}

func Auth(manager *commonjwt.Manager, publicMethods ...string) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		if containsMethod(publicMethods, info.FullMethod) {
			if permission, mapped := authorization.ResolveGRPC(info.FullMethod); mapped && authorization.IsMutation(permission.Action) {
				return nil, status.Error(codes.PermissionDenied, "mutation RPC cannot be public")
			}
			return handler(ctx, req)
		}
		if manager == nil {
			return nil, status.Error(codes.Unavailable, "authentication is not configured")
		}
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return nil, status.Error(codes.Unauthenticated, "missing authorization metadata")
		}
		values := md.Get("authorization")
		if len(values) == 0 {
			return nil, status.Error(codes.Unauthenticated, "missing authorization metadata")
		}
		parts := strings.SplitN(values[0], " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			return nil, status.Error(codes.Unauthenticated, "invalid authorization metadata")
		}
		claims, err := manager.Verify(parts[1])
		if err != nil {
			return nil, status.Error(codes.Unauthenticated, "invalid or expired access token")
		}
		ctx = commonjwt.WithClaims(ctx, claims)
		return handler(ctx, req)
	}
}

func containsMethod(methods []string, method string) bool {
	for _, candidate := range methods {
		if candidate == method {
			return true
		}
	}
	return false
}

func Timeout(defaultTimeout time.Duration) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		if _, ok := ctx.Deadline(); ok {
			return handler(ctx, req)
		}
		ctx, cancel := context.WithTimeout(ctx, defaultTimeout)
		defer cancel()
		return handler(ctx, req)
	}
}

func Trace() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		md, _ := metadata.FromIncomingContext(ctx)
		if md != nil {
			traceIDs := md.Get("x-trace-id")
			if len(traceIDs) > 0 {
				ctx = metadata.AppendToOutgoingContext(ctx, "x-trace-id", traceIDs[0])
			}
		}
		return handler(ctx, req)
	}
}

func Chain(interceptors ...grpc.UnaryServerInterceptor) grpc.ServerOption {
	return grpc.ChainUnaryInterceptor(interceptors...)
}

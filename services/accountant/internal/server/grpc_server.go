package server

import (
	"context"
	"fmt"
	"net"
	"time"

	"talabat/common/interceptor"
	commonjwt "talabat/common/jwt"
	accountantpb "talabat/services/accountant/api/v1/gen/go"
	"talabat/services/accountant/internal/middleware"

	"github.com/casbin/casbin/v2"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

type Config struct {
	Address     string
	Timeout     time.Duration
	Logger      *zap.Logger
	JWT         *commonjwt.Manager
	Enforcer    *casbin.Enforcer
	Accountant  *AccountantServiceServer
}

type GrpcServer struct {
	server   *grpc.Server
	health   *health.Server
	listener net.Listener
}

func New(cfg Config) (*GrpcServer, error) {
	if cfg.Accountant == nil {
		return nil, fmt.Errorf("accountant server is required")
	}
	listener, err := net.Listen("tcp", cfg.Address)
	if err != nil {
		return nil, fmt.Errorf("listen %q: %w", cfg.Address, err)
	}
	publicMethods := middleware.PublicMethods()
	server := grpc.NewServer(interceptor.Chain(
		interceptor.Recovery(cfg.Logger),
		interceptor.Logger(cfg.Logger),
		interceptor.Trace(),
		interceptor.Timeout(cfg.Timeout),
		interceptor.Auth(cfg.JWT, publicMethods...),
		interceptor.Casbin(cfg.Enforcer, publicMethods...),
	))

	accountantpb.RegisterAccountantServiceServer(server, cfg.Accountant)
	healthServer := health.NewServer()
	healthpb.RegisterHealthServer(server, healthServer)
	healthServer.SetServingStatus("talabat.accountant.v1.AccountantService", healthpb.HealthCheckResponse_SERVING)

	return &GrpcServer{server: server, health: healthServer, listener: listener}, nil
}

func (g *GrpcServer) Addr() string {
	return g.listener.Addr().String()
}

func (g *GrpcServer) Serve() error {
	return g.server.Serve(g.listener)
}

func (g *GrpcServer) Shutdown(ctx context.Context) error {
	g.health.Shutdown()
	done := make(chan struct{})
	go func() {
		g.server.GracefulStop()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		g.server.Stop()
		return ctx.Err()
	}
}

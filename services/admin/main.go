package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"talabat/common/authorization"
	commondb "talabat/common/db"
	commonjwt "talabat/common/jwt"
	adminconfig "talabat/services/admin/config"
	"talabat/services/admin/internal/repository"
	"talabat/services/admin/internal/server"
	"talabat/services/admin/internal/service"
	adminlogger "talabat/services/admin/logger"

	"github.com/casbin/casbin/v2"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

func main() {
	configPath := flag.String("config", "config.yaml", "path to the base config file")
	prodConfigPath := flag.String("config-prod", "", "optional path to the production config file")
	flag.Parse()

	if err := run(*configPath, *prodConfigPath); err != nil {
		fmt.Fprintf(os.Stderr, "admin service: %v\n", err)
		os.Exit(1)
	}
}

func run(configPath, prodConfigPath string) error {
	_, cfg, err := adminconfig.Load(configPath, prodConfigPath)
	if err != nil {
		return err
	}
	log, err := adminlogger.New(cfg.Logger.Level, cfg.Logger.Path)
	if err != nil {
		return fmt.Errorf("init logger: %w", err)
	}
	defer func() { _ = log.Sync() }()

	if err := validateJWTConfig(cfg.Env, cfg.JWT.Secret, cfg.JWT.Issuer); err != nil {
		return err
	}

	database, err := commondb.Open(commondb.Config{
		Driver:  cfg.Database.Driver,
		DSN:     cfg.Database.DSN,
		MaxOpen: cfg.Database.MaxOpen,
		MaxIdle: cfg.Database.MaxIdle,
	})
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	if cfg.Env == "dev" {
		if err := repository.Migrate(database); err != nil {
			return fmt.Errorf("migrate database: %w", err)
		}
	}

	enforcer, err := buildEnforcer()
	if err != nil {
		return fmt.Errorf("build authorization enforcer: %w", err)
	}

	tokens := commonjwt.New(cfg.JWT.Secret, cfg.JWT.Issuer, cfg.JWT.AccessTTL, cfg.JWT.RefreshTTL)
	repo := repository.New(database)
	svc := service.New(repo, enforcer)
	if err := svc.ReloadPolicies(context.Background()); err != nil {
		return fmt.Errorf("load authorization policies: %w", err)
	}
	adminServer := server.NewAdminServer(svc)

	address := fmt.Sprintf("%s:%d", cfg.GRPC.Host, cfg.GRPC.Port)
	grpcServer, err := server.New(server.Config{
		Address:  address,
		Timeout:  cfg.GRPC.Timeout,
		Logger:   log,
		JWT:      tokens,
		Enforcer: enforcer,
		Admin:    adminServer,
	})
	if err != nil {
		return err
	}

	serveErr := make(chan error, 1)
	go func() {
		log.Info("admin gRPC server starting", zap.String("address", grpcServer.Addr()))
		serveErr <- grpcServer.Serve()
	}()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	select {
	case err := <-serveErr:
		if err != nil && !errors.Is(err, grpc.ErrServerStopped) {
			return fmt.Errorf("serve: %w", err)
		}
		return nil
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := grpcServer.Shutdown(shutdownCtx); err != nil {
		log.Error("admin gRPC server shutdown error", zap.Error(err))
		return err
	}
	log.Info("admin gRPC server stopped")
	return nil
}

func validateJWTConfig(env, secret, issuer string) error {
	if strings.TrimSpace(secret) == "" {
		return errors.New("jwt secret is required")
	}
	if strings.TrimSpace(issuer) == "" {
		return errors.New("jwt issuer is required")
	}
	if env == "prod" && (secret == "change-me" || len(secret) < 32) {
		return errors.New("jwt secret must not use the development placeholder in production")
	}
	return nil
}

// buildEnforcer creates the default Casbin model. Policies are loaded from the
// admin-owned database on startup and republished after every policy mutation.
func buildEnforcer() (*casbin.Enforcer, error) {
	m, err := authorization.DefaultModel()
	if err != nil {
		return nil, err
	}
	return casbin.NewEnforcer(m)
}

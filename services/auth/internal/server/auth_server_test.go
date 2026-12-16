package server_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"talabat/common/authorization"
	commondb "talabat/common/db"
	commonjwt "talabat/common/jwt"
	authv1 "talabat/services/auth/api/v1/gen/go"
	"talabat/services/auth/internal/repository"
	"talabat/services/auth/internal/server"
	"talabat/services/auth/internal/service"

	"github.com/casbin/casbin/v2"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type serverFixture struct {
	client authv1.AuthServiceClient
	svc    *service.AuthService
	tokens *commonjwt.Manager
}

func newEnforcer(t *testing.T, policies ...[3]string) *casbin.Enforcer {
	t.Helper()
	m, err := authorization.DefaultModel()
	if err != nil {
		t.Fatal(err)
	}
	enforcer, err := casbin.NewEnforcer(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, policy := range policies {
		if _, err := enforcer.AddPolicy(policy[0], policy[1], policy[2]); err != nil {
			t.Fatal(err)
		}
	}
	return enforcer
}

func newServerFixture(t *testing.T, enforcer *casbin.Enforcer) serverFixture {
	t.Helper()
	database, err := commondb.Open(commondb.Config{
		Driver: "sqlite",
		DSN:    filepath.Join(t.TempDir(), "auth.db"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := repository.Migrate(database); err != nil {
		t.Fatal(err)
	}
	tokens := commonjwt.New("test-secret-value", "talabat", 15*time.Minute, 168*time.Hour)
	repo := repository.New(database)
	svc := service.New(repo, tokens, service.Config{AccessTTL: 15 * time.Minute, RefreshTTL: 168 * time.Hour})
	grpcServer, err := server.New(server.Config{
		Address:  "127.0.0.1:0",
		Timeout:  5 * time.Second,
		Logger:   zap.NewNop(),
		JWT:      tokens,
		Enforcer: enforcer,
		Auth:     server.NewAuthServer(svc),
	})
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = grpcServer.Serve() }()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = grpcServer.Shutdown(ctx)
	})

	conn, err := grpc.NewClient(grpcServer.Addr(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	return serverFixture{
		client: authv1.NewAuthServiceClient(conn),
		svc:    svc,
		tokens: tokens,
	}
}

func bearerCtx(token string) context.Context {
	return metadata.AppendToOutgoingContext(context.Background(), "authorization", "Bearer "+token)
}

func TestPublicLoginAndValidateTokenRPCs(t *testing.T) {
	f := newServerFixture(t, nil)
	ctx := context.Background()
	if _, err := f.svc.CreateUser(ctx, "user@example.com", "password123", "customer"); err != nil {
		t.Fatal(err)
	}

	tokens, err := f.client.Login(ctx, &authv1.LoginRequest{Email: "user@example.com", Password: "password123"})
	if err != nil {
		t.Fatalf("public login failed: %v", err)
	}
	if tokens.GetAccessToken() == "" || tokens.GetRefreshToken() == "" {
		t.Fatal("login must return tokens")
	}

	validation, err := f.client.ValidateToken(ctx, &authv1.ValidateTokenRequest{AccessToken: tokens.GetAccessToken()})
	if err != nil {
		t.Fatalf("public validate failed: %v", err)
	}
	if !validation.GetValid() || validation.GetRole() != "customer" {
		t.Fatalf("unexpected validation response: %+v", validation)
	}

	refreshed, err := f.client.RefreshToken(ctx, &authv1.RefreshTokenRequest{RefreshToken: tokens.GetRefreshToken()})
	if err != nil {
		t.Fatalf("public refresh failed: %v", err)
	}
	if refreshed.GetAccessToken() == "" {
		t.Fatal("refresh must return a new access token")
	}
}

func TestProtectedRPCsRequireAuthAndExactActionPermission(t *testing.T) {
	enforcer := newEnforcer(t, [3]string{"manager", "auth", "create"})
	f := newServerFixture(t, enforcer)
	ctx := context.Background()
	if _, err := f.svc.CreateUser(ctx, "seed@example.com", "password123", "customer"); err != nil {
		t.Fatal(err)
	}

	createReq := &authv1.CreateUserRequest{Email: "new@example.com", Password: "password123", Role: "customer"}

	if _, err := f.client.CreateUser(ctx, createReq); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("no token: code = %v, want Unauthenticated", status.Code(err))
	}
	if _, err := f.client.CreateUser(bearerCtx("not-a-token"), createReq); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("bad token: code = %v, want Unauthenticated", status.Code(err))
	}

	managerToken, err := f.tokens.SignAccess("admin-1", "manager", "api", uuid.NewString())
	if err != nil {
		t.Fatal(err)
	}
	created, err := f.client.CreateUser(bearerCtx(managerToken), createReq)
	if err != nil {
		t.Fatalf("create allowed for manager: %v", err)
	}
	if created.GetId() == "" {
		t.Fatal("create must return an id")
	}

	// create permission must not grant read, update, or delete.
	if _, err := f.client.GetUser(bearerCtx(managerToken), &authv1.GetUserRequest{Id: created.GetId()}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("read without read policy: code = %v, want PermissionDenied", status.Code(err))
	}
	inactive := false
	if _, err := f.client.UpdateUser(bearerCtx(managerToken), &authv1.UpdateUserRequest{Id: created.GetId(), Active: &inactive}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("update without update policy: code = %v, want PermissionDenied", status.Code(err))
	}
	if _, err := f.client.DeleteUser(bearerCtx(managerToken), &authv1.DeleteUserRequest{Id: created.GetId()}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("delete without delete policy: code = %v, want PermissionDenied", status.Code(err))
	}

	viewerToken, err := f.tokens.SignAccess("viewer-1", "viewer", "api", uuid.NewString())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.client.CreateUser(bearerCtx(viewerToken), &authv1.CreateUserRequest{
		Email: "denied@example.com", Password: "password123", Role: "customer",
	}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("viewer create: code = %v, want PermissionDenied", status.Code(err))
	}

	if _, err := enforcer.AddPolicy("manager", "auth", "read"); err != nil {
		t.Fatal(err)
	}
	got, err := f.client.GetUser(bearerCtx(managerToken), &authv1.GetUserRequest{Id: created.GetId()})
	if err != nil {
		t.Fatalf("read allowed after policy grant: %v", err)
	}
	if got.GetEmail() != "new@example.com" {
		t.Fatalf("email = %q, want new@example.com", got.GetEmail())
	}
}

func TestAuthorizationFailsClosedWithoutEnforcer(t *testing.T) {
	f := newServerFixture(t, nil)
	ctx := context.Background()
	if _, err := f.svc.CreateUser(ctx, "seed@example.com", "password123", "customer"); err != nil {
		t.Fatal(err)
	}
	managerToken, err := f.tokens.SignAccess("admin-1", "manager", "api", uuid.NewString())
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.client.CreateUser(bearerCtx(managerToken), &authv1.CreateUserRequest{
		Email: "new@example.com", Password: "password123", Role: "customer",
	})
	if status.Code(err) != codes.Unavailable {
		t.Fatalf("code = %v, want Unavailable when enforcer is missing", status.Code(err))
	}
}

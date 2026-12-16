package server_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"talabat/common/authorization"
	commondb "talabat/common/db"
	commonjwt "talabat/common/jwt"
	analysispb "talabat/services/analysis/api/v1/gen/go"
	"talabat/services/analysis/internal/repository"
	"talabat/services/analysis/internal/server"
	"talabat/services/analysis/internal/service"

	"github.com/casbin/casbin/v2"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type analysisServerFixture struct {
	client   analysispb.AnalysisServiceClient
	enforcer *casbin.Enforcer
	tokens   *commonjwt.Manager
}

func newAnalysisEnforcer(t *testing.T, policies ...[3]string) *casbin.Enforcer {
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

func newAnalysisServerFixture(t *testing.T, enforcer *casbin.Enforcer) analysisServerFixture {
	t.Helper()
	database, err := commondb.Open(commondb.Config{
		Driver: "sqlite",
		DSN:    filepath.Join(t.TempDir(), "analysis.db"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := repository.Migrate(database); err != nil {
		t.Fatal(err)
	}
	tokens := commonjwt.New("test-secret-value", "talabat", 15*time.Minute, 168*time.Hour)
	repo := repository.New(database)
	svc := service.New(repo)
	grpcServer, err := server.New(server.Config{
		Address:  "127.0.0.1:0",
		Timeout:  5 * time.Second,
		Logger:   zap.NewNop(),
		JWT:      tokens,
		Enforcer: enforcer,
		Analysis: server.NewAnalysisServiceServer(svc),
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

	return analysisServerFixture{
		client:   analysispb.NewAnalysisServiceClient(conn),
		enforcer: enforcer,
		tokens:   tokens,
	}
}

func (f analysisServerFixture) token(t *testing.T, subject, role string) string {
	t.Helper()
	token, err := f.tokens.SignAccess(subject, role, "api", uuid.NewString())
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func TestAnalysisRPCsRequireAuthAndExactActionPermission(t *testing.T) {
	enforcer := newAnalysisEnforcer(t, [3]string{"admin", "analysis", "create"})
	f := newAnalysisServerFixture(t, enforcer)
	createReq := &analysispb.CreateDashboardRequest{
		Name:        "My Dashboard",
		Description: "A test dashboard",
		OwnerId:     "admin-1",
		ConfigJson:  "{}",
	}

	if _, err := f.client.CreateDashboard(context.Background(), createReq); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("no token: code = %v, want Unauthenticated", status.Code(err))
	}
	if _, err := f.client.CreateDashboard(bearerCtx("not-a-token"), createReq); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("bad token: code = %v, want Unauthenticated", status.Code(err))
	}

	adminCtx := bearerCtx(f.token(t, "admin-1", "admin"))
	created, err := f.client.CreateDashboard(adminCtx, createReq)
	if err != nil {
		t.Fatalf("create allowed for admin: %v", err)
	}
	if created.GetName() != "My Dashboard" {
		t.Fatalf("name = %q, want My Dashboard", created.GetName())
	}

	if _, err := f.client.GetDashboard(adminCtx, &analysispb.GetDashboardRequest{Id: created.GetId()}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("read without read policy: code = %v, want PermissionDenied", status.Code(err))
	}
	if _, err := f.client.ListDashboards(adminCtx, &analysispb.ListDashboardsRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("list without read policy: code = %v, want PermissionDenied", status.Code(err))
	}
	if _, err := f.client.UpdateDashboard(adminCtx, &analysispb.UpdateDashboardRequest{Id: created.GetId()}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("update without update policy: code = %v, want PermissionDenied", status.Code(err))
	}
	if _, err := f.client.DeleteDashboard(adminCtx, &analysispb.DeleteDashboardRequest{Id: created.GetId()}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("delete without delete policy: code = %v, want PermissionDenied", status.Code(err))
	}

	viewerCtx := bearerCtx(f.token(t, "viewer-1", "viewer"))
	if _, err := f.client.CreateDashboard(viewerCtx, createReq); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("viewer create: code = %v, want PermissionDenied", status.Code(err))
	}

	if _, err := enforcer.AddPolicy("admin", "analysis", "read"); err != nil {
		t.Fatal(err)
	}
	got, err := f.client.GetDashboard(adminCtx, &analysispb.GetDashboardRequest{Id: created.GetId()})
	if err != nil {
		t.Fatalf("read allowed after policy grant: %v", err)
	}
	if got.GetName() != "My Dashboard" {
		t.Fatalf("name = %q, want My Dashboard", got.GetName())
	}
}

func TestAnalysisAuthorizationFailsClosedWithoutEnforcer(t *testing.T) {
	f := newAnalysisServerFixture(t, nil)
	adminCtx := bearerCtx(f.token(t, "admin-1", "admin"))
	_, err := f.client.CreateDashboard(adminCtx, &analysispb.CreateDashboardRequest{
		Name:        "My Dashboard",
		Description: "A test dashboard",
		OwnerId:     "admin-1",
	})
	if status.Code(err) != codes.Unavailable {
		t.Fatalf("code = %v, want Unavailable", status.Code(err))
	}
}

func bearerCtx(token string) context.Context {
	return metadata.AppendToOutgoingContext(context.Background(), "authorization", "Bearer "+token)
}

package server_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"talabat/common/authorization"
	commondb "talabat/common/db"
	commonjwt "talabat/common/jwt"
	adminv1 "talabat/services/admin/api/v1/gen/go"
	"talabat/services/admin/internal/model"
	"talabat/services/admin/internal/repository"
	"talabat/services/admin/internal/server"
	"talabat/services/admin/internal/service"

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
	client   adminv1.AdminServiceClient
	svc      *service.AdminService
	repo     *repository.GormRepository
	enforcer *casbin.Enforcer
	tokens   *commonjwt.Manager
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
		DSN:    filepath.Join(t.TempDir(), "admin.db"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := repository.Migrate(database); err != nil {
		t.Fatal(err)
	}
	tokens := commonjwt.New("test-secret-value", "talabat", 15*time.Minute, 168*time.Hour)
	repo := repository.New(database)
	svc := service.New(repo, enforcer)
	grpcServer, err := server.New(server.Config{
		Address:  "127.0.0.1:0",
		Timeout:  5 * time.Second,
		Logger:   zap.NewNop(),
		JWT:      tokens,
		Enforcer: enforcer,
		Admin:    server.NewAdminServer(svc),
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
		client:   adminv1.NewAdminServiceClient(conn),
		svc:      svc,
		repo:     repo,
		enforcer: enforcer,
		tokens:   tokens,
	}
}

func bearerCtx(token string) context.Context {
	return metadata.AppendToOutgoingContext(context.Background(), "authorization", "Bearer "+token)
}

// grant stores a policy and republishes it, matching how the admin service owns policy state.
func (f serverFixture) grant(t *testing.T, role, resource, action string) {
	t.Helper()
	policy := &model.Policy{
		ID:        uuid.NewString(),
		Role:      role,
		Resource:  resource,
		Action:    action,
		CreatedAt: time.Now().UTC(),
	}
	if err := f.repo.CreatePolicy(context.Background(), policy); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.ReloadPolicies(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestAdminRPCsRequireAuthAndExactActionPermission(t *testing.T) {
	enforcer := newEnforcer(t, [3]string{"manager", "admin", "create"})
	f := newServerFixture(t, enforcer)
	ctx := context.Background()
	seed, err := f.svc.CreateAdmin(ctx, "seed@example.com", "password123", "Seed", "manager")
	if err != nil {
		t.Fatal(err)
	}

	createReq := &adminv1.CreateAdminRequest{Email: "new@example.com", Password: "password123", Name: "New", Role: "support"}

	if _, err := f.client.CreateAdmin(ctx, createReq); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("no token: code = %v, want Unauthenticated", status.Code(err))
	}
	if _, err := f.client.CreateAdmin(bearerCtx("not-a-token"), createReq); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("bad token: code = %v, want Unauthenticated", status.Code(err))
	}

	managerToken, err := f.tokens.SignAccess("admin-1", "manager", "api", uuid.NewString())
	if err != nil {
		t.Fatal(err)
	}
	created, err := f.client.CreateAdmin(bearerCtx(managerToken), createReq)
	if err != nil {
		t.Fatalf("create allowed for manager: %v", err)
	}

	// create permission must not grant read, update, or delete.
	if _, err := f.client.GetAdmin(bearerCtx(managerToken), &adminv1.GetAdminRequest{Id: created.GetId()}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("read without read policy: code = %v, want PermissionDenied", status.Code(err))
	}
	inactive := false
	if _, err := f.client.UpdateAdmin(bearerCtx(managerToken), &adminv1.UpdateAdminRequest{Id: created.GetId(), Active: &inactive}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("update without update policy: code = %v, want PermissionDenied", status.Code(err))
	}
	if _, err := f.client.DeleteAdmin(bearerCtx(managerToken), &adminv1.DeleteAdminRequest{Id: created.GetId()}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("delete without delete policy: code = %v, want PermissionDenied", status.Code(err))
	}

	viewerToken, err := f.tokens.SignAccess("viewer-1", "viewer", "api", uuid.NewString())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.client.CreateAdmin(bearerCtx(viewerToken), &adminv1.CreateAdminRequest{
		Email: "denied@example.com", Password: "password123", Name: "Denied", Role: "support",
	}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("viewer create: code = %v, want PermissionDenied", status.Code(err))
	}

	if _, err := enforcer.AddPolicy("manager", "admin", "read"); err != nil {
		t.Fatal(err)
	}
	got, err := f.client.GetAdmin(bearerCtx(managerToken), &adminv1.GetAdminRequest{Id: created.GetId()})
	if err != nil {
		t.Fatalf("read allowed after policy grant: %v", err)
	}
	if got.GetEmail() != "new@example.com" {
		t.Fatalf("email = %q, want new@example.com", got.GetEmail())
	}
	if seed.ID == "" {
		t.Fatal("seed admin missing id")
	}
}

func TestPolicyCRUDRequiresOwnActionPermissionAndSyncsEnforcer(t *testing.T) {
	enforcer := newEnforcer(t)
	f := newServerFixture(t, enforcer)

	token, err := f.tokens.SignAccess("admin-1", "policy-manager", "api", uuid.NewString())
	if err != nil {
		t.Fatal(err)
	}
	authCtx := bearerCtx(token)

	createReq := &adminv1.CreatePolicyRequest{Role: "cashier", Resource: "payment", Action: "read"}
	if _, err := f.client.CreatePolicy(authCtx, createReq); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("create without create policy: code = %v, want PermissionDenied", status.Code(err))
	}

	f.grant(t, "policy-manager", "admin", "create")
	created, err := f.client.CreatePolicy(authCtx, createReq)
	if err != nil {
		t.Fatalf("CreatePolicy: %v", err)
	}
	if allowed, _ := enforcer.Enforce("cashier", "payment", "read"); !allowed {
		t.Fatal("new policy must be enforced after RPC")
	}

	if _, err := f.client.UpdatePolicy(authCtx, &adminv1.UpdatePolicyRequest{Id: created.GetId(), Action: stringPtr("update")}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("update without update policy: code = %v, want PermissionDenied", status.Code(err))
	}
	if _, err := f.client.DeletePolicy(authCtx, &adminv1.DeletePolicyRequest{Id: created.GetId()}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("delete without delete policy: code = %v, want PermissionDenied", status.Code(err))
	}

	f.grant(t, "policy-manager", "admin", "read")
	if _, err := f.client.ListPolicies(authCtx, &adminv1.ListPoliciesRequest{Page: 1, PageSize: 10}); err != nil {
		t.Fatalf("read allowed for policy-manager: %v", err)
	}

	f.grant(t, "policy-manager", "admin", "update")
	updated, err := f.client.UpdatePolicy(authCtx, &adminv1.UpdatePolicyRequest{Id: created.GetId(), Action: stringPtr("update")})
	if err != nil {
		t.Fatalf("UpdatePolicy after grant: %v", err)
	}
	if updated.GetAction() != "update" {
		t.Fatalf("action = %q, want update", updated.GetAction())
	}
	if allowed, _ := enforcer.Enforce("cashier", "payment", "update"); !allowed {
		t.Fatal("updated policy must be enforced")
	}

	f.grant(t, "policy-manager", "admin", "delete")
	if _, err := f.client.DeletePolicy(authCtx, &adminv1.DeletePolicyRequest{Id: created.GetId()}); err != nil {
		t.Fatalf("DeletePolicy after grant: %v", err)
	}
	if allowed, _ := enforcer.Enforce("cashier", "payment", "update"); allowed {
		t.Fatal("deleted policy must be removed from enforcer")
	}
}

func TestPolicyRPCRejectsInvalidAction(t *testing.T) {
	enforcer := newEnforcer(t, [3]string{"manager", "admin", "create"})
	f := newServerFixture(t, enforcer)
	token, err := f.tokens.SignAccess("admin-1", "manager", "api", uuid.NewString())
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.client.CreatePolicy(bearerCtx(token), &adminv1.CreatePolicyRequest{
		Role: "cashier", Resource: "payment", Action: "write",
	})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("code = %v, want InvalidArgument", status.Code(err))
	}
}

func TestAuthorizationFailsClosedWithoutEnforcer(t *testing.T) {
	f := newServerFixture(t, nil)
	token, err := f.tokens.SignAccess("admin-1", "manager", "api", uuid.NewString())
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.client.CreateAdmin(bearerCtx(token), &adminv1.CreateAdminRequest{
		Email: "new@example.com", Password: "password123", Name: "New", Role: "support",
	})
	if status.Code(err) != codes.Unavailable {
		t.Fatalf("CreateAdmin code = %v, want Unavailable", status.Code(err))
	}
	_, err = f.client.CreatePolicy(bearerCtx(token), &adminv1.CreatePolicyRequest{
		Role: "cashier", Resource: "payment", Action: "read",
	})
	if status.Code(err) != codes.Unavailable {
		t.Fatalf("CreatePolicy code = %v, want Unavailable", status.Code(err))
	}
}

func stringPtr(value string) *string {
	return &value
}

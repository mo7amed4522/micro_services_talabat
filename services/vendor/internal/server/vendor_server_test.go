package server_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"talabat/common/authorization"
	commondb "talabat/common/db"
	commonjwt "talabat/common/jwt"
	vendorv1 "talabat/services/vendor-service/api/v1/gen/go"
	"talabat/services/vendor-service/internal/repository"
	"talabat/services/vendor-service/internal/server"
	"talabat/services/vendor-service/internal/service"

	"github.com/casbin/casbin/v2"
	jwtlib "github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type serverFixture struct {
	client   vendorv1.VendorServiceClient
	svc      *service.VendorService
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
		DSN:    filepath.Join(t.TempDir(), "vendor.db"),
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
		Vendor:   server.NewVendorServer(svc),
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
		client:   vendorv1.NewVendorServiceClient(conn),
		svc:      svc,
		enforcer: enforcer,
		tokens:   tokens,
	}
}

func bearerCtx(token string) context.Context {
	return metadata.AppendToOutgoingContext(context.Background(), "authorization", "Bearer "+token)
}

func (f serverFixture) token(t *testing.T, subject, role string) string {
	t.Helper()
	token, err := f.tokens.SignAccess(subject, role, "api", uuid.NewString())
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func TestVendorRPCsRequireAuthAndExactActionPermission(t *testing.T) {
	enforcer := newEnforcer(t, [3]string{"manager", "vendor", "create"})
	f := newServerFixture(t, enforcer)
	createReq := &vendorv1.CreateVendorRequest{
		OwnerUserId: "v1", Name: "Shop", Email: "shop@example.com",
	}

	if _, err := f.client.CreateVendor(context.Background(), createReq); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("no token: code = %v, want Unauthenticated", status.Code(err))
	}
	if _, err := f.client.CreateVendor(bearerCtx("not-a-token"), createReq); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("bad token: code = %v, want Unauthenticated", status.Code(err))
	}

	managerCtx := bearerCtx(f.token(t, "manager-1", "manager"))
	created, err := f.client.CreateVendor(managerCtx, createReq)
	if err != nil {
		t.Fatalf("create allowed for manager: %v", err)
	}

	if _, err := f.client.GetVendor(managerCtx, &vendorv1.GetVendorRequest{Id: created.GetId()}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("read without read policy: code = %v, want PermissionDenied", status.Code(err))
	}
	statusValue := "approved"
	if _, err := f.client.UpdateVendor(managerCtx, &vendorv1.UpdateVendorRequest{Id: created.GetId(), Status: &statusValue}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("update without update policy: code = %v, want PermissionDenied", status.Code(err))
	}
	if _, err := f.client.DeleteVendor(managerCtx, &vendorv1.DeleteVendorRequest{Id: created.GetId()}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("delete without delete policy: code = %v, want PermissionDenied", status.Code(err))
	}

	viewerCtx := bearerCtx(f.token(t, "viewer-1", "viewer"))
	if _, err := f.client.CreateVendor(viewerCtx, createReq); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("viewer create: code = %v, want PermissionDenied", status.Code(err))
	}

	if _, err := enforcer.AddPolicy("manager", "vendor", "read"); err != nil {
		t.Fatal(err)
	}
	got, err := f.client.GetVendor(managerCtx, &vendorv1.GetVendorRequest{Id: created.GetId()})
	if err != nil {
		t.Fatalf("read allowed after policy grant: %v", err)
	}
	if got.GetStatus() != "pending" {
		t.Fatalf("status = %q, want pending", got.GetStatus())
	}
}

func TestVendorRPCEnforcesOwnershipAndStatusRules(t *testing.T) {
	enforcer := newEnforcer(t,
		[3]string{"vendor", "vendor", "create"},
		[3]string{"vendor", "vendor", "read"},
		[3]string{"vendor", "vendor", "update"},
	)
	f := newServerFixture(t, enforcer)

	managerCtx := commonjwt.WithClaims(context.Background(), &commonjwt.Claims{
		RegisteredClaims: jwtlib.RegisteredClaims{Subject: "manager-1"},
		Role:             "manager",
		Scope:            "api",
	})
	other, err := f.svc.Create(managerCtx, "v2", "Other Shop", "", "other@example.com", "", "")
	if err != nil {
		t.Fatal(err)
	}

	vendorCtx := bearerCtx(f.token(t, "v1", "vendor"))
	if _, err := f.client.CreateVendor(vendorCtx, &vendorv1.CreateVendorRequest{
		OwnerUserId: "v2", Name: "Fake", Email: "fake@example.com",
	}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("create for another owner: code = %v, want PermissionDenied", status.Code(err))
	}
	own, err := f.client.CreateVendor(vendorCtx, &vendorv1.CreateVendorRequest{
		OwnerUserId: "v1", Name: "Own Shop", Email: "own@example.com",
	})
	if err != nil {
		t.Fatalf("create own profile: %v", err)
	}
	if _, err := f.client.GetVendor(vendorCtx, &vendorv1.GetVendorRequest{Id: own.GetId()}); err != nil {
		t.Fatalf("get own profile: %v", err)
	}
	if _, err := f.client.GetVendor(vendorCtx, &vendorv1.GetVendorRequest{Id: other.ID}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("get other profile: code = %v, want PermissionDenied", status.Code(err))
	}
	statusValue := "approved"
	if _, err := f.client.UpdateVendor(vendorCtx, &vendorv1.UpdateVendorRequest{Id: own.GetId(), Status: &statusValue}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("self status change: code = %v, want PermissionDenied", status.Code(err))
	}
	name := "Own Renamed"
	if _, err := f.client.UpdateVendor(vendorCtx, &vendorv1.UpdateVendorRequest{Id: own.GetId(), Name: &name}); err != nil {
		t.Fatalf("update own name: %v", err)
	}

	list, err := f.client.ListVendors(vendorCtx, &vendorv1.ListVendorsRequest{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("list own vendors: %v", err)
	}
	if list.GetTotal() != 1 || len(list.GetVendors()) != 1 || list.GetVendors()[0].GetOwnerUserId() != "v1" {
		t.Fatalf("vendor list must contain only own records: %+v", list)
	}
}

func TestAuthorizationFailsClosedWithoutEnforcer(t *testing.T) {
	f := newServerFixture(t, nil)
	managerCtx := bearerCtx(f.token(t, "manager-1", "manager"))
	_, err := f.client.CreateVendor(managerCtx, &vendorv1.CreateVendorRequest{
		OwnerUserId: "v1", Name: "Shop", Email: "shop@example.com",
	})
	if status.Code(err) != codes.Unavailable {
		t.Fatalf("code = %v, want Unavailable", status.Code(err))
	}
}

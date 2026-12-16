package server_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"talabat/common/authorization"
	commondb "talabat/common/db"
	commonjwt "talabat/common/jwt"
	inventorypb "talabat/services/inventory/api/v1/gen/go"
	"talabat/services/inventory/internal/repository"
	"talabat/services/inventory/internal/server"
	"talabat/services/inventory/internal/service"

	"github.com/casbin/casbin/v2"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type inventoryServerFixture struct {
	client   inventorypb.InventoryServiceClient
	enforcer *casbin.Enforcer
	tokens   *commonjwt.Manager
}

func newInventoryEnforcer(t *testing.T, policies ...[3]string) *casbin.Enforcer {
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

func newInventoryServerFixture(t *testing.T, enforcer *casbin.Enforcer) inventoryServerFixture {
	t.Helper()
	database, err := commondb.Open(commondb.Config{
		Driver: "sqlite",
		DSN:    filepath.Join(t.TempDir(), "inventory.db"),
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
		Address:   "127.0.0.1:0",
		Timeout:   5 * time.Second,
		Logger:    zap.NewNop(),
		JWT:       tokens,
		Enforcer:  enforcer,
		Inventory: server.NewInventoryServiceServer(svc),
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

	return inventoryServerFixture{
		client:   inventorypb.NewInventoryServiceClient(conn),
		enforcer: enforcer,
		tokens:   tokens,
	}
}

func (f inventoryServerFixture) token(t *testing.T, subject, role string) string {
	t.Helper()
	token, err := f.tokens.SignAccess(subject, role, "api", uuid.NewString())
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func TestInventoryRPCsRequireAuthAndExactActionPermission(t *testing.T) {
	enforcer := newInventoryEnforcer(t, [3]string{"admin", "inventory", "create"})
	f := newInventoryServerFixture(t, enforcer)
	createReq := &inventorypb.CreateItemRequest{
		ProductId: "prod-1",
		VendorId:  "vendor-1",
		Warehouse: "wh-1",
		Quantity:  10,
	}

	if _, err := f.client.CreateItem(context.Background(), createReq); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("no token: code = %v, want Unauthenticated", status.Code(err))
	}
	if _, err := f.client.CreateItem(bearerCtx("not-a-token"), createReq); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("bad token: code = %v, want Unauthenticated", status.Code(err))
	}

	adminCtx := bearerCtx(f.token(t, "admin-1", "admin"))
	created, err := f.client.CreateItem(adminCtx, createReq)
	if err != nil {
		t.Fatalf("create allowed for admin: %v", err)
	}
	if created.GetProductId() != "prod-1" {
		t.Fatalf("product_id = %q, want prod-1", created.GetProductId())
	}

	if _, err := f.client.GetItem(adminCtx, &inventorypb.GetItemRequest{Id: created.GetId()}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("read without read policy: code = %v, want PermissionDenied", status.Code(err))
	}
	if _, err := f.client.ListItems(adminCtx, &inventorypb.ListItemsRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("list without read policy: code = %v, want PermissionDenied", status.Code(err))
	}
	if _, err := f.client.UpdateItem(adminCtx, &inventorypb.UpdateItemRequest{Id: created.GetId()}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("update without update policy: code = %v, want PermissionDenied", status.Code(err))
	}
	if _, err := f.client.DeleteItem(adminCtx, &inventorypb.DeleteItemRequest{Id: created.GetId()}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("delete without delete policy: code = %v, want PermissionDenied", status.Code(err))
	}

	viewerCtx := bearerCtx(f.token(t, "viewer-1", "viewer"))
	if _, err := f.client.CreateItem(viewerCtx, createReq); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("viewer create: code = %v, want PermissionDenied", status.Code(err))
	}

	if _, err := enforcer.AddPolicy("admin", "inventory", "read"); err != nil {
		t.Fatal(err)
	}
	got, err := f.client.GetItem(adminCtx, &inventorypb.GetItemRequest{Id: created.GetId()})
	if err != nil {
		t.Fatalf("read allowed after policy grant: %v", err)
	}
	if got.GetProductId() != "prod-1" {
		t.Fatalf("product_id = %q, want prod-1", got.GetProductId())
	}
}

func TestInventoryAuthorizationFailsClosedWithoutEnforcer(t *testing.T) {
	f := newInventoryServerFixture(t, nil)
	adminCtx := bearerCtx(f.token(t, "admin-1", "admin"))
	_, err := f.client.CreateItem(adminCtx, &inventorypb.CreateItemRequest{
		ProductId: "prod-1",
		VendorId:  "vendor-1",
		Warehouse: "wh-1",
		Quantity:  10,
	})
	if status.Code(err) != codes.Unavailable {
		t.Fatalf("code = %v, want Unavailable", status.Code(err))
	}
}

func bearerCtx(token string) context.Context {
	return metadata.AppendToOutgoingContext(context.Background(), "authorization", "Bearer "+token)
}

package server_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"talabat/common/authorization"
	commondb "talabat/common/db"
	commonjwt "talabat/common/jwt"
	productpb "talabat/services/product/api/v1/gen/go"
	"talabat/services/product/internal/repository"
	"talabat/services/product/internal/server"
	"talabat/services/product/internal/service"

	"github.com/casbin/casbin/v2"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type productServerFixture struct {
	client   productpb.ProductServiceClient
	enforcer *casbin.Enforcer
	tokens   *commonjwt.Manager
}

func newProductEnforcer(t *testing.T, policies ...[3]string) *casbin.Enforcer {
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

func newProductServerFixture(t *testing.T, enforcer *casbin.Enforcer) productServerFixture {
	t.Helper()
	database, err := commondb.Open(commondb.Config{
		Driver: "sqlite",
		DSN:    filepath.Join(t.TempDir(), "product.db"),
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
		Product:  server.NewProductServiceServer(svc),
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

	return productServerFixture{
		client:   productpb.NewProductServiceClient(conn),
		enforcer: enforcer,
		tokens:   tokens,
	}
}

func bearerCtx(token string) context.Context {
	return metadata.AppendToOutgoingContext(context.Background(), "authorization", "Bearer "+token)
}

func (f productServerFixture) token(t *testing.T, subject, role string) string {
	t.Helper()
	token, err := f.tokens.SignAccess(subject, role, "api", uuid.NewString())
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func TestProductRPCsRequireAuthAndExactActionPermission(t *testing.T) {
	enforcer := newProductEnforcer(t, [3]string{"admin", "product", "create"})
	f := newProductServerFixture(t, enforcer)
	createReq := &productpb.CreateProductRequest{
		Name:        "Test Product",
		Description: "A test product",
		CategoryId:  "cat-1",
		VendorId:    "vendor-1",
		PriceCents:  1000,
		Currency:    "USD",
		Sku:         "sku-001",
	}

	if _, err := f.client.CreateProduct(context.Background(), createReq); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("no token: code = %v, want Unauthenticated", status.Code(err))
	}
	if _, err := f.client.CreateProduct(bearerCtx("not-a-token"), createReq); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("bad token: code = %v, want Unauthenticated", status.Code(err))
	}

	adminCtx := bearerCtx(f.token(t, "admin-1", "admin"))
	created, err := f.client.CreateProduct(adminCtx, createReq)
	if err != nil {
		t.Fatalf("create allowed for admin: %v", err)
	}
	if created.GetName() != "Test Product" {
		t.Fatalf("name = %q, want Test Product", created.GetName())
	}
	if created.GetSku() != "sku-001" {
		t.Fatalf("sku = %q, want sku-001", created.GetSku())
	}

	// create permission must not grant read, update, or delete.
	if _, err := f.client.GetProduct(bearerCtx(f.token(t, "admin-1", "admin")), &productpb.GetProductRequest{Id: created.GetId()}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("read without read policy: code = %v, want PermissionDenied", status.Code(err))
	}
	if _, err := f.client.ListProducts(bearerCtx(f.token(t, "admin-1", "admin")), &productpb.ListProductsRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("list without read policy: code = %v, want PermissionDenied", status.Code(err))
	}
	if _, err := f.client.UpdateProduct(bearerCtx(f.token(t, "admin-1", "admin")), &productpb.UpdateProductRequest{Id: created.GetId()}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("update without update policy: code = %v, want PermissionDenied", status.Code(err))
	}
	if _, err := f.client.DeleteProduct(bearerCtx(f.token(t, "admin-1", "admin")), &productpb.DeleteProductRequest{Id: created.GetId()}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("delete without delete policy: code = %v, want PermissionDenied", status.Code(err))
	}

	viewerCtx := bearerCtx(f.token(t, "viewer-1", "viewer"))
	if _, err := f.client.CreateProduct(viewerCtx, createReq); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("viewer create: code = %v, want PermissionDenied", status.Code(err))
	}

	if _, err := enforcer.AddPolicy("admin", "product", "read"); err != nil {
		t.Fatal(err)
	}
	got, err := f.client.GetProduct(bearerCtx(f.token(t, "admin-1", "admin")), &productpb.GetProductRequest{Id: created.GetId()})
	if err != nil {
		t.Fatalf("read allowed after policy grant: %v", err)
	}
	if got.GetName() != "Test Product" {
		t.Fatalf("name = %q, want Test Product", got.GetName())
	}
}

func TestProductAuthorizationFailsClosedWithoutEnforcer(t *testing.T) {
	f := newProductServerFixture(t, nil)
	adminCtx := bearerCtx(f.token(t, "admin-1", "admin"))
	_, err := f.client.CreateProduct(adminCtx, &productpb.CreateProductRequest{
		Name:        "Test Product",
		Description: "A test product",
		CategoryId:  "cat-1",
		VendorId:    "vendor-1",
		PriceCents:  1000,
		Currency:    "USD",
		Sku:         "sku-001",
	})
	if status.Code(err) != codes.Unavailable {
		t.Fatalf("code = %v, want Unavailable", status.Code(err))
	}
}

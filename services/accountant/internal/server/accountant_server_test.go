package server_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"talabat/common/authorization"
	commondb "talabat/common/db"
	commonjwt "talabat/common/jwt"
	accountantpb "talabat/services/accountant/api/v1/gen/go"
	"talabat/services/accountant/internal/repository"
	"talabat/services/accountant/internal/server"
	"talabat/services/accountant/internal/service"

	"github.com/casbin/casbin/v2"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type accountantServerFixture struct {
	client   accountantpb.AccountantServiceClient
	enforcer *casbin.Enforcer
	tokens   *commonjwt.Manager
}

func newAccountantEnforcer(t *testing.T, policies ...[3]string) *casbin.Enforcer {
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

func newAccountantServerFixture(t *testing.T, enforcer *casbin.Enforcer) accountantServerFixture {
	t.Helper()
	database, err := commondb.Open(commondb.Config{
		Driver: "sqlite",
		DSN:    filepath.Join(t.TempDir(), "accountant.db"),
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
		Address:     "127.0.0.1:0",
		Timeout:     5 * time.Second,
		Logger:      zap.NewNop(),
		JWT:         tokens,
		Enforcer:    enforcer,
		Accountant:  server.NewAccountantServiceServer(svc),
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

	return accountantServerFixture{
		client:   accountantpb.NewAccountantServiceClient(conn),
		enforcer: enforcer,
		tokens:   tokens,
	}
}

func (f accountantServerFixture) token(t *testing.T, subject, role string) string {
	t.Helper()
	token, err := f.tokens.SignAccess(subject, role, "api", uuid.NewString())
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func TestAccountantRPCsRequireAuthAndExactActionPermission(t *testing.T) {
	enforcer := newAccountantEnforcer(t, [3]string{"admin", "accountant", "create"})
	f := newAccountantServerFixture(t, enforcer)
	createReq := &accountantpb.CreateInvoiceRequest{
		Number:      "INV-001",
		CustomerId:  "cust-1",
		AmountCents: 1000,
		Currency:    "USD",
		DueAt:       0,
	}

	if _, err := f.client.CreateInvoice(context.Background(), createReq); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("no token: code = %v, want Unauthenticated", status.Code(err))
	}
	if _, err := f.client.CreateInvoice(bearerCtx("not-a-token"), createReq); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("bad token: code = %v, want Unauthenticated", status.Code(err))
	}

	adminCtx := bearerCtx(f.token(t, "admin-1", "admin"))
	created, err := f.client.CreateInvoice(adminCtx, createReq)
	if err != nil {
		t.Fatalf("create allowed for admin: %v", err)
	}
	if created.GetNumber() != "INV-001" {
		t.Fatalf("number = %q, want INV-001", created.GetNumber())
	}

	if _, err := f.client.GetInvoice(adminCtx, &accountantpb.GetInvoiceRequest{Id: created.GetId()}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("read without read policy: code = %v, want PermissionDenied", status.Code(err))
	}
	if _, err := f.client.ListInvoices(adminCtx, &accountantpb.ListInvoicesRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("list without read policy: code = %v, want PermissionDenied", status.Code(err))
	}
	if _, err := f.client.UpdateInvoice(adminCtx, &accountantpb.UpdateInvoiceRequest{Id: created.GetId()}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("update without update policy: code = %v, want PermissionDenied", status.Code(err))
	}
	if _, err := f.client.DeleteInvoice(adminCtx, &accountantpb.DeleteInvoiceRequest{Id: created.GetId()}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("delete without delete policy: code = %v, want PermissionDenied", status.Code(err))
	}

	viewerCtx := bearerCtx(f.token(t, "viewer-1", "viewer"))
	if _, err := f.client.CreateInvoice(viewerCtx, createReq); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("viewer create: code = %v, want PermissionDenied", status.Code(err))
	}

	if _, err := enforcer.AddPolicy("admin", "accountant", "read"); err != nil {
		t.Fatal(err)
	}
	got, err := f.client.GetInvoice(adminCtx, &accountantpb.GetInvoiceRequest{Id: created.GetId()})
	if err != nil {
		t.Fatalf("read allowed after policy grant: %v", err)
	}
	if got.GetNumber() != "INV-001" {
		t.Fatalf("number = %q, want INV-001", got.GetNumber())
	}
}

func TestAccountantAuthorizationFailsClosedWithoutEnforcer(t *testing.T) {
	f := newAccountantServerFixture(t, nil)
	adminCtx := bearerCtx(f.token(t, "admin-1", "admin"))
	_, err := f.client.CreateInvoice(adminCtx, &accountantpb.CreateInvoiceRequest{
		Number:      "INV-001",
		CustomerId:  "cust-1",
		AmountCents: 1000,
		Currency:    "USD",
	})
	if status.Code(err) != codes.Unavailable {
		t.Fatalf("code = %v, want Unavailable", status.Code(err))
	}
}

func bearerCtx(token string) context.Context {
	return metadata.AppendToOutgoingContext(context.Background(), "authorization", "Bearer "+token)
}

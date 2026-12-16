package server_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"talabat/common/authorization"
	commondb "talabat/common/db"
	commonjwt "talabat/common/jwt"
	paymentpb "talabat/services/payment/api/v1/gen/go"
	"talabat/services/payment/internal/repository"
	"talabat/services/payment/internal/server"
	"talabat/services/payment/internal/service"

	"github.com/casbin/casbin/v2"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type paymentServerFixture struct {
	client   paymentpb.PaymentServiceClient
	enforcer *casbin.Enforcer
	tokens   *commonjwt.Manager
}

func newPaymentEnforcer(t *testing.T, policies ...[3]string) *casbin.Enforcer {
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

func newPaymentServerFixture(t *testing.T, enforcer *casbin.Enforcer) paymentServerFixture {
	t.Helper()
	database, err := commondb.Open(commondb.Config{
		Driver: "sqlite",
		DSN:    filepath.Join(t.TempDir(), "payment.db"),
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
		Payment:   server.NewPaymentServiceServer(svc),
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

	return paymentServerFixture{
		client:   paymentpb.NewPaymentServiceClient(conn),
		enforcer: enforcer,
		tokens:   tokens,
	}
}

func (f paymentServerFixture) token(t *testing.T, subject, role string) string {
	t.Helper()
	token, err := f.tokens.SignAccess(subject, role, "api", uuid.NewString())
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func TestPaymentRPCsRequireAuthAndExactActionPermission(t *testing.T) {
	enforcer := newPaymentEnforcer(t, [3]string{"admin", "payment", "create"})
	f := newPaymentServerFixture(t, enforcer)
	createReq := &paymentpb.CreatePaymentAttemptRequest{
		OrderRef:    "order-1",
		CustomerId:  "cust-1",
		AmountCents: 1000,
		Currency:    "USD",
		Method:      "card",
	}

	if _, err := f.client.CreatePaymentAttempt(context.Background(), createReq); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("no token: code = %v, want Unauthenticated", status.Code(err))
	}
	if _, err := f.client.CreatePaymentAttempt(bearerCtx("not-a-token"), createReq); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("bad token: code = %v, want Unauthenticated", status.Code(err))
	}

	adminCtx := bearerCtx(f.token(t, "admin-1", "admin"))
	created, err := f.client.CreatePaymentAttempt(adminCtx, createReq)
	if err != nil {
		t.Fatalf("create allowed for admin: %v", err)
	}
	if created.GetOrderRef() != "order-1" {
		t.Fatalf("order_ref = %q, want order-1", created.GetOrderRef())
	}

	if _, err := f.client.GetPaymentAttempt(adminCtx, &paymentpb.GetPaymentAttemptRequest{Id: created.GetId()}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("read without read policy: code = %v, want PermissionDenied", status.Code(err))
	}
	if _, err := f.client.ListPaymentAttempts(adminCtx, &paymentpb.ListPaymentAttemptsRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("list without read policy: code = %v, want PermissionDenied", status.Code(err))
	}
	if _, err := f.client.UpdatePaymentAttempt(adminCtx, &paymentpb.UpdatePaymentAttemptRequest{Id: created.GetId()}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("update without update policy: code = %v, want PermissionDenied", status.Code(err))
	}
	if _, err := f.client.DeletePaymentAttempt(adminCtx, &paymentpb.DeletePaymentAttemptRequest{Id: created.GetId()}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("delete without delete policy: code = %v, want PermissionDenied", status.Code(err))
	}

	viewerCtx := bearerCtx(f.token(t, "viewer-1", "viewer"))
	if _, err := f.client.CreatePaymentAttempt(viewerCtx, createReq); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("viewer create: code = %v, want PermissionDenied", status.Code(err))
	}

	if _, err := enforcer.AddPolicy("admin", "payment", "read"); err != nil {
		t.Fatal(err)
	}
	got, err := f.client.GetPaymentAttempt(adminCtx, &paymentpb.GetPaymentAttemptRequest{Id: created.GetId()})
	if err != nil {
		t.Fatalf("read allowed after policy grant: %v", err)
	}
	if got.GetOrderRef() != "order-1" {
		t.Fatalf("order_ref = %q, want order-1", got.GetOrderRef())
	}
}

func TestPaymentAuthorizationFailsClosedWithoutEnforcer(t *testing.T) {
	f := newPaymentServerFixture(t, nil)
	adminCtx := bearerCtx(f.token(t, "admin-1", "admin"))
	_, err := f.client.CreatePaymentAttempt(adminCtx, &paymentpb.CreatePaymentAttemptRequest{
		OrderRef:    "order-1",
		CustomerId:  "cust-1",
		AmountCents: 1000,
		Currency:    "USD",
		Method:      "card",
	})
	if status.Code(err) != codes.Unavailable {
		t.Fatalf("code = %v, want Unavailable", status.Code(err))
	}
}

func bearerCtx(token string) context.Context {
	return metadata.AppendToOutgoingContext(context.Background(), "authorization", "Bearer "+token)
}

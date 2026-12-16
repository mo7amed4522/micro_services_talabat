package server_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"talabat/common/authorization"
	commondb "talabat/common/db"
	commonjwt "talabat/common/jwt"
	customerv1 "talabat/services/customer/api/v1/gen/go"
	"talabat/services/customer/internal/repository"
	"talabat/services/customer/internal/server"
	"talabat/services/customer/internal/service"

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
	client   customerv1.CustomerServiceClient
	svc      *service.CustomerService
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
		DSN:    filepath.Join(t.TempDir(), "customer.db"),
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
		Customer: server.NewCustomerServer(svc),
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
		client:   customerv1.NewCustomerServiceClient(conn),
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

func TestCustomerRPCsRequireAuthAndExactActionPermission(t *testing.T) {
	enforcer := newEnforcer(t, [3]string{"manager", "customer", "create"})
	f := newServerFixture(t, enforcer)
	createReq := &customerv1.CreateCustomerRequest{
		UserId: "u1", FirstName: "Ali", LastName: "Hassan", Email: "ali@example.com",
	}

	if _, err := f.client.CreateCustomer(context.Background(), createReq); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("no token: code = %v, want Unauthenticated", status.Code(err))
	}
	if _, err := f.client.CreateCustomer(bearerCtx("not-a-token"), createReq); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("bad token: code = %v, want Unauthenticated", status.Code(err))
	}

	managerCtx := bearerCtx(f.token(t, "manager-1", "manager"))
	created, err := f.client.CreateCustomer(managerCtx, createReq)
	if err != nil {
		t.Fatalf("create allowed for manager: %v", err)
	}

	// create permission must not grant read, update, or delete.
	if _, err := f.client.GetCustomer(managerCtx, &customerv1.GetCustomerRequest{Id: created.GetId()}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("read without read policy: code = %v, want PermissionDenied", status.Code(err))
	}
	inactive := false
	if _, err := f.client.UpdateCustomer(managerCtx, &customerv1.UpdateCustomerRequest{Id: created.GetId(), Active: &inactive}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("update without update policy: code = %v, want PermissionDenied", status.Code(err))
	}
	if _, err := f.client.DeleteCustomer(managerCtx, &customerv1.DeleteCustomerRequest{Id: created.GetId()}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("delete without delete policy: code = %v, want PermissionDenied", status.Code(err))
	}

	viewerCtx := bearerCtx(f.token(t, "viewer-1", "viewer"))
	if _, err := f.client.CreateCustomer(viewerCtx, createReq); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("viewer create: code = %v, want PermissionDenied", status.Code(err))
	}

	if _, err := enforcer.AddPolicy("manager", "customer", "read"); err != nil {
		t.Fatal(err)
	}
	got, err := f.client.GetCustomer(managerCtx, &customerv1.GetCustomerRequest{Id: created.GetId()})
	if err != nil {
		t.Fatalf("read allowed after policy grant: %v", err)
	}
	if got.GetEmail() != "ali@example.com" {
		t.Fatalf("email = %q, want ali@example.com", got.GetEmail())
	}
}

func TestCustomerRPCEnforcesOwnership(t *testing.T) {
	enforcer := newEnforcer(t,
		[3]string{"customer", "customer", "create"},
		[3]string{"customer", "customer", "read"},
	)
	f := newServerFixture(t, enforcer)

	managerCtx := commonjwt.WithClaims(context.Background(), &commonjwt.Claims{
		RegisteredClaims: jwtlib.RegisteredClaims{Subject: "manager-1"},
		Role:             "manager",
		Scope:            "api",
	})
	other, err := f.svc.Create(managerCtx, "u2", "Other", "User", "other@example.com", "", "")
	if err != nil {
		t.Fatal(err)
	}

	customerCtx := bearerCtx(f.token(t, "u1", "customer"))
	if _, err := f.client.CreateCustomer(customerCtx, &customerv1.CreateCustomerRequest{
		UserId: "u2", FirstName: "Fake", LastName: "User", Email: "fake@example.com",
	}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("create for another user: code = %v, want PermissionDenied", status.Code(err))
	}
	own, err := f.client.CreateCustomer(customerCtx, &customerv1.CreateCustomerRequest{
		UserId: "u1", FirstName: "Own", LastName: "User", Email: "own@example.com",
	})
	if err != nil {
		t.Fatalf("create own profile: %v", err)
	}
	if _, err := f.client.GetCustomer(customerCtx, &customerv1.GetCustomerRequest{Id: own.GetId()}); err != nil {
		t.Fatalf("get own profile: %v", err)
	}
	if _, err := f.client.GetCustomer(customerCtx, &customerv1.GetCustomerRequest{Id: other.ID}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("get other profile: code = %v, want PermissionDenied", status.Code(err))
	}
	list, err := f.client.ListCustomers(customerCtx, &customerv1.ListCustomersRequest{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("list own profiles: %v", err)
	}
	if list.GetTotal() != 1 || len(list.GetCustomers()) != 1 || list.GetCustomers()[0].GetUserId() != "u1" {
		t.Fatalf("customer list must contain only own records: %+v", list)
	}
}

func TestAuthorizationFailsClosedWithoutEnforcer(t *testing.T) {
	f := newServerFixture(t, nil)
	managerCtx := bearerCtx(f.token(t, "manager-1", "manager"))
	_, err := f.client.CreateCustomer(managerCtx, &customerv1.CreateCustomerRequest{
		UserId: "u1", FirstName: "Ali", LastName: "Hassan", Email: "ali@example.com",
	})
	if status.Code(err) != codes.Unavailable {
		t.Fatalf("code = %v, want Unavailable", status.Code(err))
	}
}

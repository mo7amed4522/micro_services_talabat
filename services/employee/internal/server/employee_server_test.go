package server_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"talabat/common/authorization"
	commondb "talabat/common/db"
	commonjwt "talabat/common/jwt"
	employeepb "talabat/services/employee/api/v1/gen/go"
	"talabat/services/employee/internal/repository"
	"talabat/services/employee/internal/server"
	"talabat/services/employee/internal/service"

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
	client   employeepb.EmployeeServiceClient
	svc      *service.EmployeeService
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
		DSN:    filepath.Join(t.TempDir(), "employee.db"),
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
		Employee: server.NewEmployeeServer(svc),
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
		client:   employeepb.NewEmployeeServiceClient(conn),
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

func TestEmployeeRPCsRequireAuthAndExactActionPermission(t *testing.T) {
	enforcer := newEnforcer(t, [3]string{"manager", "employee", "create"})
	f := newServerFixture(t, enforcer)
	createReq := &employeepb.CreateEmployeeRequest{
		FirstName: "Ali", LastName: "Hassan", Email: "ali@example.com", DepartmentId: "dept-1", Position: "Engineer",
	}

	if _, err := f.client.CreateEmployee(context.Background(), createReq); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("no token: code = %v, want Unauthenticated", status.Code(err))
	}
	if _, err := f.client.CreateEmployee(bearerCtx("not-a-token"), createReq); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("bad token: code = %v, want Unauthenticated", status.Code(err))
	}

	managerCtx := bearerCtx(f.token(t, "manager-1", "manager"))
	created, err := f.client.CreateEmployee(managerCtx, createReq)
	if err != nil {
		t.Fatalf("create allowed for manager: %v", err)
	}
	if created.GetUserId() != "manager-1" {
		t.Fatalf("user_id = %q, want token subject manager-1", created.GetUserId())
	}

	// create permission must not grant read, update, or delete.
	if _, err := f.client.GetEmployee(managerCtx, &employeepb.GetEmployeeRequest{Id: created.GetId()}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("read without read policy: code = %v, want PermissionDenied", status.Code(err))
	}
	inactive := false
	if _, err := f.client.UpdateEmployee(managerCtx, &employeepb.UpdateEmployeeRequest{Id: created.GetId(), Active: &inactive}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("update without update policy: code = %v, want PermissionDenied", status.Code(err))
	}
	if _, err := f.client.DeleteEmployee(managerCtx, &employeepb.DeleteEmployeeRequest{Id: created.GetId()}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("delete without delete policy: code = %v, want PermissionDenied", status.Code(err))
	}

	viewerCtx := bearerCtx(f.token(t, "viewer-1", "viewer"))
	if _, err := f.client.CreateEmployee(viewerCtx, createReq); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("viewer create: code = %v, want PermissionDenied", status.Code(err))
	}

	if _, err := enforcer.AddPolicy("manager", "employee", "read"); err != nil {
		t.Fatal(err)
	}
	got, err := f.client.GetEmployee(managerCtx, &employeepb.GetEmployeeRequest{Id: created.GetId()})
	if err != nil {
		t.Fatalf("read allowed after policy grant: %v", err)
	}
	if got.GetEmail() != "ali@example.com" {
		t.Fatalf("email = %q, want ali@example.com", got.GetEmail())
	}
}

func TestEmployeeRPCEnforcesOwnership(t *testing.T) {
	enforcer := newEnforcer(t,
		[3]string{"employee", "employee", "create"},
		[3]string{"employee", "employee", "read"},
	)
	f := newServerFixture(t, enforcer)

	managerCtx := commonjwt.WithClaims(context.Background(), &commonjwt.Claims{
		RegisteredClaims: jwtlib.RegisteredClaims{Subject: "manager-1"},
		Role:             "manager",
		Scope:            "api",
	})
	other, err := f.svc.Create(managerCtx, "Other", "User", "other@example.com", "", "", "")
	if err != nil {
		t.Fatal(err)
	}

	employeeCtx := bearerCtx(f.token(t, "e1", "employee"))
	own, err := f.client.CreateEmployee(employeeCtx, &employeepb.CreateEmployeeRequest{
		FirstName: "Own", LastName: "User", Email: "own@example.com",
	})
	if err != nil {
		t.Fatalf("create own profile: %v", err)
	}
	if own.GetUserId() != "e1" {
		t.Fatalf("user_id = %q, want token subject e1", own.GetUserId())
	}
	if _, err := f.client.GetEmployee(employeeCtx, &employeepb.GetEmployeeRequest{Id: own.GetId()}); err != nil {
		t.Fatalf("get own profile: %v", err)
	}
	if _, err := f.client.GetEmployee(employeeCtx, &employeepb.GetEmployeeRequest{Id: other.ID}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("get other profile: code = %v, want PermissionDenied", status.Code(err))
	}
	list, err := f.client.ListEmployees(employeeCtx, &employeepb.ListEmployeesRequest{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("list own profiles: %v", err)
	}
	if list.GetTotal() != 1 || len(list.GetEmployees()) != 1 || list.GetEmployees()[0].GetUserId() != "e1" {
		t.Fatalf("employee list must contain only own records: %+v", list)
	}
}

func TestAuthorizationFailsClosedWithoutEnforcer(t *testing.T) {
	f := newServerFixture(t, nil)
	managerCtx := bearerCtx(f.token(t, "manager-1", "manager"))
	_, err := f.client.CreateEmployee(managerCtx, &employeepb.CreateEmployeeRequest{
		FirstName: "Ali", LastName: "Hassan", Email: "ali@example.com",
	})
	if status.Code(err) != codes.Unavailable {
		t.Fatalf("code = %v, want Unavailable", status.Code(err))
	}
}

package server_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"talabat/common/authorization"
	commondb "talabat/common/db"
	commonjwt "talabat/common/jwt"
	hrpb "talabat/services/hr/api/v1/gen/go"
	"talabat/services/hr/internal/repository"
	"talabat/services/hr/internal/server"
	"talabat/services/hr/internal/service"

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
	client   hrpb.HRServiceClient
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
		DSN:    filepath.Join(t.TempDir(), "hr.db"),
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
		HR:       server.NewHRServer(svc),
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
		client:   hrpb.NewHRServiceClient(conn),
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

func TestHRRPCsRequireAuthAndExactActionPermission(t *testing.T) {
	enforcer := newEnforcer(t, [3]string{"manager", "hr", "create"})
	f := newServerFixture(t, enforcer)
	createReq := &hrpb.CreateLeaveRequestRequest{
		EmployeeId: "emp-1", Type: "annual", StartDate: 100, EndDate: 200, Reason: "Trip",
	}

	if _, err := f.client.CreateLeaveRequest(context.Background(), createReq); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("no token: code = %v, want Unauthenticated", status.Code(err))
	}
	if _, err := f.client.CreateLeaveRequest(bearerCtx("not-a-token"), createReq); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("bad token: code = %v, want Unauthenticated", status.Code(err))
	}

	managerCtx := bearerCtx(f.token(t, "manager-1", "manager"))
	created, err := f.client.CreateLeaveRequest(managerCtx, createReq)
	if err != nil {
		t.Fatalf("create allowed for manager: %v", err)
	}
	if created.GetStatus() != "pending" {
		t.Fatalf("status = %q, want pending", created.GetStatus())
	}

	// create permission must not grant read, update, or delete.
	if _, err := f.client.GetLeaveRequest(managerCtx, &hrpb.GetLeaveRequestRequest{Id: created.GetId()}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("read without read policy: code = %v, want PermissionDenied", status.Code(err))
	}
	approved := "approved"
	if _, err := f.client.UpdateLeaveRequest(managerCtx, &hrpb.UpdateLeaveRequestRequest{Id: created.GetId(), Status: &approved}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("update without update policy: code = %v, want PermissionDenied", status.Code(err))
	}
	if _, err := f.client.DeleteLeaveRequest(managerCtx, &hrpb.DeleteLeaveRequestRequest{Id: created.GetId()}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("delete without delete policy: code = %v, want PermissionDenied", status.Code(err))
	}

	viewerCtx := bearerCtx(f.token(t, "viewer-1", "viewer"))
	if _, err := f.client.CreateLeaveRequest(viewerCtx, createReq); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("viewer create: code = %v, want PermissionDenied", status.Code(err))
	}

	if _, err := enforcer.AddPolicy("manager", "hr", "read"); err != nil {
		t.Fatal(err)
	}
	got, err := f.client.GetLeaveRequest(managerCtx, &hrpb.GetLeaveRequestRequest{Id: created.GetId()})
	if err != nil {
		t.Fatalf("read allowed after policy grant: %v", err)
	}
	if got.GetType() != "annual" {
		t.Fatalf("type = %q, want annual", got.GetType())
	}
}

func TestHRRPCEnforcesApprovalRoleBoundary(t *testing.T) {
	enforcer := newEnforcer(t,
		[3]string{"employee", "hr", "create"},
		[3]string{"employee", "hr", "update"},
	)
	f := newServerFixture(t, enforcer)

	employeeCtx := bearerCtx(f.token(t, "emp-1", "employee"))
	created, err := f.client.CreateLeaveRequest(employeeCtx, &hrpb.CreateLeaveRequestRequest{
		EmployeeId: "emp-1", Type: "sick", StartDate: 100, EndDate: 150,
	})
	if err != nil {
		t.Fatalf("create own request: %v", err)
	}
	approved := "approved"
	if _, err := f.client.UpdateLeaveRequest(employeeCtx, &hrpb.UpdateLeaveRequestRequest{Id: created.GetId(), Status: &approved}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("employee approve: code = %v, want PermissionDenied", status.Code(err))
	}
	cancelled := "cancelled"
	updated, err := f.client.UpdateLeaveRequest(employeeCtx, &hrpb.UpdateLeaveRequestRequest{Id: created.GetId(), Status: &cancelled})
	if err != nil {
		t.Fatalf("employee cancel own request: %v", err)
	}
	if updated.GetStatus() != "cancelled" {
		t.Fatalf("status = %q, want cancelled", updated.GetStatus())
	}
}

func TestAuthorizationFailsClosedWithoutEnforcer(t *testing.T) {
	f := newServerFixture(t, nil)
	managerCtx := bearerCtx(f.token(t, "manager-1", "manager"))
	_, err := f.client.CreateLeaveRequest(managerCtx, &hrpb.CreateLeaveRequestRequest{
		EmployeeId: "emp-1", Type: "annual", StartDate: 100, EndDate: 200,
	})
	if status.Code(err) != codes.Unavailable {
		t.Fatalf("code = %v, want Unavailable", status.Code(err))
	}
}

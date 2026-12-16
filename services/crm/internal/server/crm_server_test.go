package server_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"talabat/common/authorization"
	commondb "talabat/common/db"
	commonjwt "talabat/common/jwt"
	crmpb "talabat/services/crm/api/v1/gen/go"
	"talabat/services/crm/internal/repository"
	"talabat/services/crm/internal/server"
	"talabat/services/crm/internal/service"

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
	client   crmpb.CRMServiceClient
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
		DSN:    filepath.Join(t.TempDir(), "crm.db"),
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
		CRM:      server.NewCRMServiceServer(svc),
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
		client:   crmpb.NewCRMServiceClient(conn),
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

func TestCRMRPCsRequireAuthAndExactActionPermission(t *testing.T) {
	enforcer := newEnforcer(t, [3]string{"manager", "crm", "create"})
	f := newServerFixture(t, enforcer)
	createReq := &crmpb.CreateLeadRequest{
		CustomerId: "cust-1", Name: "Jane", Email: "jane@example.com", AssignedTo: "agent-1",
	}

	if _, err := f.client.CreateLead(context.Background(), createReq); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("no token: code = %v, want Unauthenticated", status.Code(err))
	}
	if _, err := f.client.CreateLead(bearerCtx("not-a-token"), createReq); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("bad token: code = %v, want Unauthenticated", status.Code(err))
	}

	managerCtx := bearerCtx(f.token(t, "manager-1", "manager"))
	created, err := f.client.CreateLead(managerCtx, createReq)
	if err != nil {
		t.Fatalf("create allowed for manager: %v", err)
	}
	if created.GetStatus() != "new" {
		t.Fatalf("status = %q, want new", created.GetStatus())
	}

	// create permission grants both create RPCs but must not grant read, update, or delete.
	interaction, err := f.client.CreateInteraction(managerCtx, &crmpb.CreateInteractionRequest{LeadId: created.GetId(), Channel: "call"})
	if err != nil {
		t.Fatalf("interaction create allowed by crm/create: %v", err)
	}
	if interaction.GetOwnerId() != "manager-1" {
		t.Fatalf("owner_id = %q, want manager-1", interaction.GetOwnerId())
	}
	if _, err := f.client.ListInteractions(managerCtx, &crmpb.ListInteractionsRequest{LeadId: created.GetId()}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("interaction list without read policy: code = %v, want PermissionDenied", status.Code(err))
	}
	if _, err := f.client.GetLead(managerCtx, &crmpb.GetLeadRequest{Id: created.GetId()}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("read without read policy: code = %v, want PermissionDenied", status.Code(err))
	}
	qualified := "qualified"
	if _, err := f.client.UpdateLead(managerCtx, &crmpb.UpdateLeadRequest{Id: created.GetId(), Status: &qualified}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("update without update policy: code = %v, want PermissionDenied", status.Code(err))
	}
	if _, err := f.client.DeleteLead(managerCtx, &crmpb.DeleteLeadRequest{Id: created.GetId()}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("delete without delete policy: code = %v, want PermissionDenied", status.Code(err))
	}

	viewerCtx := bearerCtx(f.token(t, "viewer-1", "viewer"))
	if _, err := f.client.CreateLead(viewerCtx, createReq); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("viewer create: code = %v, want PermissionDenied", status.Code(err))
	}

	if _, err := enforcer.AddPolicy("manager", "crm", "read"); err != nil {
		t.Fatal(err)
	}
	got, err := f.client.GetLead(managerCtx, &crmpb.GetLeadRequest{Id: created.GetId()})
	if err != nil {
		t.Fatalf("read allowed after policy grant: %v", err)
	}
	if got.GetName() != "Jane" {
		t.Fatalf("name = %q, want Jane", got.GetName())
	}
}

func TestCRMInteractionRPCsUseOwnerFromToken(t *testing.T) {
	enforcer := newEnforcer(t,
		[3]string{"agent", "crm", "create"},
		[3]string{"agent", "crm", "read"},
	)
	f := newServerFixture(t, enforcer)
	agentCtx := bearerCtx(f.token(t, "agent-1", "agent"))

	created, err := f.client.CreateLead(agentCtx, &crmpb.CreateLeadRequest{
		Name: "Jane", Email: "jane@example.com",
	})
	if err != nil {
		t.Fatalf("create own lead: %v", err)
	}
	if created.GetAssignedTo() != "agent-1" {
		t.Fatalf("assigned_to = %q, want agent-1", created.GetAssignedTo())
	}
	interaction, err := f.client.CreateInteraction(agentCtx, &crmpb.CreateInteractionRequest{
		LeadId: created.GetId(), Channel: "Email", Note: "Sent intro",
	})
	if err != nil {
		t.Fatalf("create interaction: %v", err)
	}
	if interaction.GetOwnerId() != "agent-1" || interaction.GetChannel() != "email" {
		t.Fatalf("unexpected interaction: %+v", interaction)
	}
	list, err := f.client.ListInteractions(agentCtx, &crmpb.ListInteractionsRequest{LeadId: created.GetId()})
	if err != nil || list.GetTotal() != 1 {
		t.Fatalf("list interactions: err=%v total=%d", err, list.GetTotal())
	}
}

func TestCRMAuthorizationFailsClosedWithoutEnforcer(t *testing.T) {
	f := newServerFixture(t, nil)
	managerCtx := bearerCtx(f.token(t, "manager-1", "manager"))
	_, err := f.client.CreateLead(managerCtx, &crmpb.CreateLeadRequest{
		Name: "Jane", Email: "jane@example.com",
	})
	if status.Code(err) != codes.Unavailable {
		t.Fatalf("code = %v, want Unavailable", status.Code(err))
	}
}

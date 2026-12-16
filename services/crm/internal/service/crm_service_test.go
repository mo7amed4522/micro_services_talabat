package service_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	commondb "talabat/common/db"
	"talabat/common/errs"
	commonjwt "talabat/common/jwt"
	"talabat/services/crm/internal/repository"
	"talabat/services/crm/internal/service"

	jwtlib "github.com/golang-jwt/jwt/v5"
)

type fixture struct {
	repo *repository.GormRepository
	svc  *service.CRMService
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	database, err := commondb.Open(commondb.Config{
		Driver: "sqlite",
		DSN:    filepath.Join(t.TempDir(), "crm.db"),
	})
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	if err := repository.Migrate(database); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	repo := repository.New(database)
	return fixture{repo: repo, svc: service.New(repo)}
}

func claimsCtx(role, subject string) context.Context {
	return commonjwt.WithClaims(context.Background(), &commonjwt.Claims{
		RegisteredClaims: jwtlib.RegisteredClaims{Subject: subject},
		Role:             role,
		Scope:            "api",
	})
}

func TestLeadCRUDValidationAndPagination(t *testing.T) {
	f := newFixture(t)
	ctx := claimsCtx("manager", "manager-1")

	invalid := []struct {
		label, name, email, phone, company, source, assignedTo string
	}{
		{"empty name", "", "a@b.com", "", "", "", ""},
		{"invalid email", "Lead", "bad", "", "", "", ""},
		{"phone too long", "Lead", "a@b.com", string(make([]byte, 40)), "", "", ""},
		{"source too long", "Lead", "a@b.com", "", "", string(make([]byte, 70)), ""},
		{"customer too long", "Lead", "a@b.com", "", "", "", ""},
	}
	for i, test := range invalid {
		t.Run(test.label, func(t *testing.T) {
			customerID := ""
			if i == len(invalid)-1 {
				customerID = string(make([]byte, 50))
			}
			_, err := f.svc.CreateLead(ctx, customerID, test.name, test.email, test.phone, test.company, test.source, test.assignedTo)
			if !errors.Is(err, errs.ErrInvalidArgument) {
				t.Fatalf("err = %v, want InvalidArgument", err)
			}
		})
	}

	created, err := f.svc.CreateLead(ctx, "cust-1", " Jane ", " JANE@Example.COM ", " 123 ", " Acme ", " Web ", " agent-1 ")
	if err != nil {
		t.Fatalf("CreateLead: %v", err)
	}
	if created.Status != "new" || created.Email != "jane@example.com" || created.Name != "Jane" {
		t.Fatalf("unexpected lead: %+v", created)
	}
	if _, err := f.svc.CreateLead(ctx, "cust-2", "Bob", "bob@example.com", "", "", "web", "agent-2"); err != nil {
		t.Fatal(err)
	}

	got, err := f.svc.GetLead(ctx, created.ID)
	if err != nil || got.ID != created.ID {
		t.Fatalf("GetLead: %v %+v", err, got)
	}

	leads, total, page, size, err := f.svc.ListLeads(ctx, 1, 1, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if total != 2 || len(leads) != 1 || page != 1 || size != 1 {
		t.Fatalf("ListLeads: total=%d len=%d page=%d size=%d", total, len(leads), page, size)
	}
	_, total, _, _, err = f.svc.ListLeads(ctx, 1, 20, "", "agent-1")
	if err != nil || total != 1 {
		t.Fatalf("assigned filter: err=%v total=%d", err, total)
	}
	if _, _, _, _, err := f.svc.ListLeads(ctx, 1, 20, "unknown", ""); !errors.Is(err, errs.ErrInvalidArgument) {
		t.Fatalf("invalid status filter err = %v, want InvalidArgument", err)
	}

	qualified := "qualified"
	updated, err := f.svc.UpdateLead(ctx, created.ID, nil, nil, nil, nil, &qualified, nil)
	if err != nil {
		t.Fatalf("UpdateLead: %v", err)
	}
	if updated.Status != "qualified" {
		t.Fatalf("status not updated: %+v", updated)
	}
	_, total, _, _, err = f.svc.ListLeads(ctx, 1, 20, "qualified", "")
	if err != nil || total != 1 {
		t.Fatalf("status filter: err=%v total=%d", err, total)
	}
	badStatus := "bogus"
	if _, err := f.svc.UpdateLead(ctx, created.ID, nil, nil, nil, nil, &badStatus, nil); !errors.Is(err, errs.ErrInvalidArgument) {
		t.Fatalf("invalid status update err = %v, want InvalidArgument", err)
	}

	interaction, err := f.svc.CreateInteraction(ctx, created.ID, " Call ", " First call ")
	if err != nil {
		t.Fatalf("CreateInteraction: %v", err)
	}
	if interaction.Channel != "call" || interaction.OwnerID != "manager-1" || interaction.Note != "First call" {
		t.Fatalf("unexpected interaction: %+v", interaction)
	}
	if _, err := f.svc.CreateInteraction(ctx, "missing", "call", ""); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("interaction for missing lead err = %v, want NotFound", err)
	}
	if _, err := f.svc.CreateInteraction(ctx, created.ID, "", ""); !errors.Is(err, errs.ErrInvalidArgument) {
		t.Fatalf("empty channel err = %v, want InvalidArgument", err)
	}
	interactions, total, _, _, err := f.svc.ListInteractions(ctx, 1, 20, created.ID)
	if err != nil || total != 1 || interactions[0].ID != interaction.ID {
		t.Fatalf("ListInteractions: err=%v total=%d", err, total)
	}

	if err := f.svc.DeleteLead(ctx, created.ID); err != nil {
		t.Fatalf("DeleteLead: %v", err)
	}
	if _, err := f.svc.GetLead(ctx, created.ID); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("GetLead after delete err = %v, want NotFound", err)
	}
	if err := f.svc.DeleteLead(ctx, created.ID); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("second DeleteLead err = %v, want NotFound", err)
	}
	_, total, _, _, err = f.svc.ListLeads(ctx, 1, 20, "", "")
	if err != nil || total != 1 {
		t.Fatalf("soft-deleted lead listed: err=%v total=%d", err, total)
	}

	if _, err := f.svc.CreateLead(context.Background(), "", "Jane", "jane@example.com", "", "", "", ""); !errors.Is(err, errs.ErrUnauthenticated) {
		t.Fatalf("missing claims err = %v, want Unauthenticated", err)
	}
}

func TestLeadAgentOwnership(t *testing.T) {
	f := newFixture(t)
	agentCtx := claimsCtx("agent", "agent-1")
	otherAgentCtx := claimsCtx("agent", "agent-2")
	managerCtx := claimsCtx("manager", "manager-1")

	// Agent cannot create a lead assigned to another user.
	if _, err := f.svc.CreateLead(agentCtx, "", "Jane", "jane@example.com", "", "", "", "agent-2"); !errors.Is(err, errs.ErrPermissionDenied) {
		t.Fatalf("agent create for other err = %v, want PermissionDenied", err)
	}

	// Agent requires lead_id to list interactions.
	if _, _, _, _, err := f.svc.ListInteractions(agentCtx, 1, 20, ""); !errors.Is(err, errs.ErrInvalidArgument) {
		t.Fatalf("agent list interactions without lead_id err = %v, want InvalidArgument", err)
	}
	// Agent can list interactions for its own lead.
	ownLead, err := f.svc.CreateLead(agentCtx, "", "Own Lead", "own@example.com", "", "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.CreateInteraction(agentCtx, ownLead.ID, "call", "note"); err != nil {
		t.Fatal(err)
	}
	interactions, total, _, _, err := f.svc.ListInteractions(agentCtx, 1, 20, ownLead.ID)
	if err != nil || total != 1 || len(interactions) != 1 {
		t.Fatalf("agent list own lead interactions: err=%v total=%d len=%d", err, total, len(interactions))
	}
	// Agent cannot list interactions for another agent's lead.
	otherLead, err := f.svc.CreateLead(managerCtx, "", "Other Lead", "other@example.com", "", "", "", "agent-2")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.CreateInteraction(managerCtx, otherLead.ID, "call", "note"); err != nil {
		t.Fatal(err)
	}
	if _, _, _, _, err := f.svc.ListInteractions(agentCtx, 1, 20, otherLead.ID); !errors.Is(err, errs.ErrPermissionDenied) {
		t.Fatalf("agent list other lead interactions err = %v, want PermissionDenied", err)
	}
	// Empty assigned_to defaults to the agent subject.
	own, err := f.svc.CreateLead(agentCtx, "", "Jane", "jane@example.com", "", "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if own.AssignedTo != "agent-1" {
		t.Fatalf("assigned_to = %q, want agent-1", own.AssignedTo)
	}

	if _, err := f.svc.GetLead(otherAgentCtx, own.ID); !errors.Is(err, errs.ErrPermissionDenied) {
		t.Fatalf("other agent GetLead err = %v, want PermissionDenied", err)
	}
	otherLead, err = f.svc.CreateLead(managerCtx, "", "Bob", "bob@example.com", "", "", "", "agent-2")
	if err != nil {
		t.Fatal(err)
	}
	leads, total, _, _, err := f.svc.ListLeads(agentCtx, 1, 20, "", "")
	if err != nil || total != 2 || len(leads) != 2 {
		t.Fatalf("agent list: err=%v total=%d leads=%v", err, total, leads)
	}
	reassign := "agent-2"
	if _, err := f.svc.UpdateLead(agentCtx, own.ID, nil, nil, nil, nil, nil, &reassign); !errors.Is(err, errs.ErrPermissionDenied) {
		t.Fatalf("agent reassign err = %v, want PermissionDenied", err)
	}
	if _, err := f.svc.CreateInteraction(otherAgentCtx, own.ID, "call", ""); !errors.Is(err, errs.ErrPermissionDenied) {
		t.Fatalf("other agent interaction err = %v, want PermissionDenied", err)
	}
	if err := f.svc.DeleteLead(agentCtx, otherLead.ID); !errors.Is(err, errs.ErrPermissionDenied) {
		t.Fatalf("agent delete other lead err = %v, want PermissionDenied", err)
	}
	if err := f.svc.DeleteLead(agentCtx, own.ID); err != nil {
		t.Fatal(err)
	}
}

package service_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"talabat/common/authorization"
	commondb "talabat/common/db"
	"talabat/common/errs"
	"talabat/services/admin/internal/repository"
	"talabat/services/admin/internal/service"

	"github.com/casbin/casbin/v2"
	"golang.org/x/crypto/bcrypt"
)

type fixture struct {
	repo     *repository.GormRepository
	svc      *service.AdminService
	enforcer *casbin.Enforcer
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	database, err := commondb.Open(commondb.Config{
		Driver: "sqlite",
		DSN:    filepath.Join(t.TempDir(), "admin.db"),
	})
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	if err := repository.Migrate(database); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	m, err := authorization.DefaultModel()
	if err != nil {
		t.Fatal(err)
	}
	enforcer, err := casbin.NewEnforcer(m)
	if err != nil {
		t.Fatal(err)
	}
	repo := repository.New(database)
	return fixture{repo: repo, svc: service.New(repo, enforcer), enforcer: enforcer}
}

func TestAdminCRUDAndValidation(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	invalid := []struct {
		name     string
		email    string
		password string
		nameVal  string
		role     string
	}{
		{"invalid email", "bad", "password123", "Root", "superadmin"},
		{"short password", "a@example.com", "short", "Root", "superadmin"},
		{"empty name", "a@example.com", "password123", "  ", "superadmin"},
		{"empty role", "a@example.com", "password123", "Root", " "},
	}
	for _, test := range invalid {
		t.Run(test.name, func(t *testing.T) {
			_, err := f.svc.CreateAdmin(ctx, test.email, test.password, test.nameVal, test.role)
			if !errors.Is(err, errs.ErrInvalidArgument) {
				t.Fatalf("err = %v, want InvalidArgument", err)
			}
		})
	}

	created, err := f.svc.CreateAdmin(ctx, " Root@Example.com ", "password123", " Root ", "superadmin")
	if err != nil {
		t.Fatalf("CreateAdmin: %v", err)
	}
	if created.Email != "root@example.com" || created.Name != "Root" || !created.Active {
		t.Fatalf("unexpected admin: %+v", created)
	}
	stored, err := f.repo.GetAdminByID(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.PasswordHash == "password123" || stored.PasswordHash == "" {
		t.Fatal("raw password must never be stored")
	}
	if bcrypt.CompareHashAndPassword([]byte(stored.PasswordHash), []byte("password123")) != nil {
		t.Fatal("stored hash does not match password")
	}

	if _, err := f.svc.CreateAdmin(ctx, "ROOT@example.com", "password123", "Dup", "superadmin"); !errors.Is(err, errs.ErrAlreadyExists) {
		t.Fatalf("duplicate email err = %v, want AlreadyExists", err)
	}
	if _, err := f.svc.CreateAdmin(ctx, "second@example.com", "password123", "Second", "support"); err != nil {
		t.Fatal(err)
	}

	admins, total, page, size, err := f.svc.ListAdmins(ctx, 1, 1, "")
	if err != nil {
		t.Fatal(err)
	}
	if total != 2 || len(admins) != 1 || page != 1 || size != 1 {
		t.Fatalf("got total=%d len=%d page=%d size=%d", total, len(admins), page, size)
	}
	_, total, _, _, err = f.svc.ListAdmins(ctx, 0, 0, "support")
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 {
		t.Fatalf("role filter total = %d, want 1", total)
	}

	newName := "Renamed"
	newRole := "admin"
	inactive := false
	updated, err := f.svc.UpdateAdmin(ctx, created.ID, &newName, &newRole, &inactive)
	if err != nil {
		t.Fatalf("UpdateAdmin: %v", err)
	}
	if updated.Name != newName || updated.Role != newRole || updated.Active {
		t.Fatalf("update not applied: %+v", updated)
	}

	if err := f.svc.DeleteAdmin(ctx, created.ID); err != nil {
		t.Fatalf("DeleteAdmin: %v", err)
	}
	if _, err := f.svc.GetAdmin(ctx, created.ID); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("GetAdmin after delete err = %v, want NotFound", err)
	}
	if err := f.svc.DeleteAdmin(ctx, created.ID); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("second delete err = %v, want NotFound", err)
	}
	_, total, _, _, err = f.svc.ListAdmins(ctx, 1, 20, "")
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 {
		t.Fatalf("soft-deleted admin must not be listed, total = %d", total)
	}
}

func TestRoleCRUD(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	if _, err := f.svc.CreateRole(ctx, "", "", nil); !errors.Is(err, errs.ErrInvalidArgument) {
		t.Fatalf("empty role name err = %v, want InvalidArgument", err)
	}
	if _, err := f.svc.CreateRole(ctx, "manager", "", []string{" "}); !errors.Is(err, errs.ErrInvalidArgument) {
		t.Fatalf("blank permission err = %v, want InvalidArgument", err)
	}

	role, err := f.svc.CreateRole(ctx, "manager", "Manages catalog", []string{"product:read", "product:read", "product:update"})
	if err != nil {
		t.Fatalf("CreateRole: %v", err)
	}
	if len(role.Permissions) != 2 {
		t.Fatalf("permissions not normalized: %+v", role.Permissions)
	}
	if _, err := f.svc.CreateRole(ctx, "manager", "dup", nil); !errors.Is(err, errs.ErrAlreadyExists) {
		t.Fatalf("duplicate role err = %v, want AlreadyExists", err)
	}

	stored, err := f.svc.GetRole(ctx, role.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Name != "manager" || len(stored.Permissions) != 2 {
		t.Fatalf("permissions did not round-trip: %+v", stored)
	}

	roles, total, _, _, err := f.svc.ListRoles(ctx, 1, 20)
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(roles) != 1 {
		t.Fatalf("ListRoles: total=%d len=%d", total, len(roles))
	}

	description := "Updated"
	updated, err := f.svc.UpdateRole(ctx, role.ID, &description, nil)
	if err != nil {
		t.Fatalf("UpdateRole: %v", err)
	}
	if updated.Description != description || len(updated.Permissions) != 0 {
		t.Fatalf("permissions should be replaced by provided list: %+v", updated)
	}

	if err := f.svc.DeleteRole(ctx, role.ID); err != nil {
		t.Fatalf("DeleteRole: %v", err)
	}
	if _, err := f.svc.GetRole(ctx, role.ID); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("GetRole after delete err = %v, want NotFound", err)
	}
}

func TestPolicyCRUDSyncsEnforcer(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	if _, err := f.svc.CreatePolicy(ctx, "manager", "product", "write"); !errors.Is(err, errs.ErrInvalidArgument) {
		t.Fatalf("invalid action err = %v, want InvalidArgument", err)
	}
	if _, err := f.svc.CreatePolicy(ctx, "manager", "bad resource!", "read"); !errors.Is(err, errs.ErrInvalidArgument) {
		t.Fatalf("invalid resource err = %v, want InvalidArgument", err)
	}
	if _, err := f.svc.CreatePolicy(ctx, "", "product", "read"); !errors.Is(err, errs.ErrInvalidArgument) {
		t.Fatalf("empty role err = %v, want InvalidArgument", err)
	}

	policy, err := f.svc.CreatePolicy(ctx, "manager", "Product", "READ")
	if err != nil {
		t.Fatalf("CreatePolicy: %v", err)
	}
	if policy.Resource != "product" || policy.Action != "read" {
		t.Fatalf("policy not normalized: %+v", policy)
	}
	allowed, err := f.enforcer.Enforce("manager", "product", "read")
	if err != nil {
		t.Fatal(err)
	}
	if !allowed {
		t.Fatal("created policy must be enforced")
	}

	if _, err := f.svc.CreatePolicy(ctx, "manager", "product", "read"); !errors.Is(err, errs.ErrAlreadyExists) {
		t.Fatalf("duplicate policy err = %v, want AlreadyExists", err)
	}

	policies, total, _, _, err := f.svc.ListPolicies(ctx, 1, 20, "manager", "product")
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(policies) != 1 {
		t.Fatalf("ListPolicies: total=%d len=%d", total, len(policies))
	}

	newAction := "update"
	updated, err := f.svc.UpdatePolicy(ctx, policy.ID, nil, &newAction)
	if err != nil {
		t.Fatalf("UpdatePolicy: %v", err)
	}
	if updated.Action != "update" {
		t.Fatalf("action = %q, want update", updated.Action)
	}
	if allowed, _ := f.enforcer.Enforce("manager", "product", "read"); allowed {
		t.Fatal("old permission must be removed from enforcer")
	}
	if allowed, _ := f.enforcer.Enforce("manager", "product", "update"); !allowed {
		t.Fatal("updated permission must be enforced")
	}

	if err := f.svc.DeletePolicy(ctx, policy.ID); err != nil {
		t.Fatalf("DeletePolicy: %v", err)
	}
	if allowed, _ := f.enforcer.Enforce("manager", "product", "update"); allowed {
		t.Fatal("deleted policy must be removed from enforcer")
	}
	if err := f.svc.DeletePolicy(ctx, policy.ID); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("second delete err = %v, want NotFound", err)
	}

	// Policies with the same role, resource, and action can be created again after delete.
	if _, err := f.svc.CreatePolicy(ctx, "manager", "product", "update"); err != nil {
		t.Fatalf("re-create after delete: %v", err)
	}
}

func TestDeleteRoleRemovesItsPolicies(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	role, err := f.svc.CreateRole(ctx, "cashier", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.CreatePolicy(ctx, "cashier", "payment", "read"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.CreatePolicy(ctx, "cashier", "payment", "create"); err != nil {
		t.Fatal(err)
	}

	if err := f.svc.DeleteRole(ctx, role.ID); err != nil {
		t.Fatalf("DeleteRole: %v", err)
	}
	policies, total, _, _, err := f.svc.ListPolicies(ctx, 1, 20, "cashier", "")
	if err != nil {
		t.Fatal(err)
	}
	if total != 0 || len(policies) != 0 {
		t.Fatalf("role policies were not removed: total=%d", total)
	}
	for _, action := range []string{"read", "create"} {
		if allowed, _ := f.enforcer.Enforce("cashier", "payment", action); allowed {
			t.Fatalf("policy for deleted role still enforced: %s", action)
		}
	}
}

func TestPolicyMutationsFailClosedWithoutEnforcer(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	svc := service.New(f.repo, nil)

	if err := svc.ReloadPolicies(ctx); err != nil {
		t.Fatalf("ReloadPolicies without enforcer: %v", err)
	}
	if _, err := svc.CreatePolicy(ctx, "manager", "product", "read"); !errors.Is(err, errs.ErrUnavailable) {
		t.Fatalf("CreatePolicy err = %v, want Unavailable", err)
	}
	if _, total, _, _, err := f.svc.ListPolicies(ctx, 1, 20, "", ""); err != nil {
		t.Fatal(err)
	} else if total != 0 {
		t.Fatalf("failed policy mutation must not persist, total = %d", total)
	}
}

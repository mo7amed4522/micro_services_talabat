package service_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	commondb "talabat/common/db"
	"talabat/common/errs"
	commonjwt "talabat/common/jwt"
	"talabat/services/department/internal/repository"
	"talabat/services/department/internal/service"

	jwtlib "github.com/golang-jwt/jwt/v5"
)

type fixture struct {
	repo *repository.GormRepository
	svc  *service.DepartmentService
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	database, err := commondb.Open(commondb.Config{
		Driver: "sqlite",
		DSN:    filepath.Join(t.TempDir(), "department.db"),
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

func TestDepartmentCRUDAndValidation(t *testing.T) {
	f := newFixture(t)
	ctx := claimsCtx("manager", "manager-1")

	invalid := []struct {
		label, name, description, parentID string
	}{
		{"empty name", "", "", ""},
		{"name too long", string(make([]byte, 130)), "", ""},
		{"description too long", "IT", string(make([]byte, 1100)), ""},
		{"parent too long", "IT", "", string(make([]byte, 40))},
	}
	for _, test := range invalid {
		t.Run(test.label, func(t *testing.T) {
			_, err := f.svc.Create(ctx, test.name, test.description, test.parentID)
			if !errors.Is(err, errs.ErrInvalidArgument) {
				t.Fatalf("err = %v, want InvalidArgument", err)
			}
		})
	}

	root, err := f.svc.Create(ctx, " IT ", " Information Technology ", "")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if root.Name != "IT" || root.Description != "Information Technology" || !root.Active {
		t.Fatalf("unexpected department: %+v", root)
	}
	if _, err := f.svc.Create(ctx, "HR", "", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Create(ctx, "IT", "", ""); !errors.Is(err, errs.ErrAlreadyExists) {
		t.Fatalf("duplicate name err = %v, want AlreadyExists", err)
	}
	if _, err := f.svc.Create(ctx, "Ops", "", "missing-parent"); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("missing parent err = %v, want NotFound", err)
	}

	child, err := f.svc.Create(ctx, "Backend", "", root.ID)
	if err != nil {
		t.Fatalf("Create child: %v", err)
	}

	got, err := f.svc.Get(ctx, child.ID)
	if err != nil || got.ID != child.ID {
		t.Fatalf("Get: %v %+v", err, got)
	}

	departments, total, page, size, err := f.svc.List(ctx, 1, 1, "", false)
	if err != nil {
		t.Fatal(err)
	}
	if total != 3 || len(departments) != 1 || page != 1 || size != 1 {
		t.Fatalf("List: total=%d len=%d page=%d size=%d", total, len(departments), page, size)
	}
	_, total, _, _, err = f.svc.List(ctx, 1, 20, root.ID, false)
	if err != nil || total != 1 {
		t.Fatalf("parent filter: err=%v total=%d", err, total)
	}

	newName := "Platform"
	inactive := false
	updated, err := f.svc.Update(ctx, child.ID, &newName, nil, nil, &inactive)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Name != newName || updated.Active {
		t.Fatalf("update not applied: %+v", updated)
	}
	_, total, _, _, err = f.svc.List(ctx, 1, 20, "", true)
	if err != nil || total != 2 {
		t.Fatalf("active filter: err=%v total=%d", err, total)
	}

	// Reject cycles and self-parenting.
	if _, err := f.svc.Update(ctx, root.ID, nil, nil, &child.ID, nil); !errors.Is(err, errs.ErrInvalidArgument) {
		t.Fatalf("cycle err = %v, want InvalidArgument", err)
	}
	if _, err := f.svc.Update(ctx, root.ID, nil, nil, &root.ID, nil); !errors.Is(err, errs.ErrInvalidArgument) {
		t.Fatalf("self parent err = %v, want InvalidArgument", err)
	}
	if _, err := f.svc.Update(ctx, child.ID, nil, nil, &root.ID, nil); err != nil {
		t.Fatalf("valid parent update err = %v", err)
	}

	// A department with children cannot be deleted.
	if err := f.svc.Delete(ctx, root.ID); !errors.Is(err, errs.ErrAborted) {
		t.Fatalf("delete parent err = %v, want Aborted", err)
	}

	if err := f.svc.Delete(ctx, child.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := f.svc.Get(ctx, child.ID); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("Get after delete err = %v, want NotFound", err)
	}
	if err := f.svc.Delete(ctx, child.ID); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("second delete err = %v, want NotFound", err)
	}
	_, total, _, _, err = f.svc.List(ctx, 1, 20, "", false)
	if err != nil || total != 2 {
		t.Fatalf("soft-deleted department listed: err=%v total=%d", err, total)
	}

	if _, err := f.svc.Create(context.Background(), "No", "Claims", ""); !errors.Is(err, errs.ErrUnauthenticated) {
		t.Fatalf("missing claims err = %v, want Unauthenticated", err)
	}
	if _, _, _, _, err := f.svc.List(context.Background(), 1, 20, "", false); !errors.Is(err, errs.ErrUnauthenticated) {
		t.Fatalf("list missing claims err = %v, want Unauthenticated", err)
	}
}

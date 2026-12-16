package service_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	commondb "talabat/common/db"
	"talabat/common/errs"
	commonjwt "talabat/common/jwt"
	"talabat/services/vendor-service/internal/repository"
	"talabat/services/vendor-service/internal/service"

	jwtlib "github.com/golang-jwt/jwt/v5"
)

type fixture struct {
	repo *repository.GormRepository
	svc  *service.VendorService
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	database, err := commondb.Open(commondb.Config{
		Driver: "sqlite",
		DSN:    filepath.Join(t.TempDir(), "vendor.db"),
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

func TestVendorCRUDAndValidation(t *testing.T) {
	f := newFixture(t)
	ctx := claimsCtx("manager", "manager-1")

	invalid := []struct {
		name                       string
		ownerID, vendorName, email string
	}{
		{"empty owner id", "", "Shop", "shop@example.com"},
		{"invalid email", "v1", "Shop", "bad-email"},
		{"empty name", "v1", "  ", "shop@example.com"},
	}
	for _, test := range invalid {
		t.Run(test.name, func(t *testing.T) {
			_, err := f.svc.Create(ctx, test.ownerID, test.vendorName, "", test.email, "", "")
			if !errors.Is(err, errs.ErrInvalidArgument) {
				t.Fatalf("err = %v, want InvalidArgument", err)
			}
		})
	}

	created, err := f.svc.Create(ctx, "v1", " Shop ", "Desc", " Shop@Example.com ", "123", "Cairo")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.Email != "shop@example.com" || created.Name != "Shop" || created.Status != "pending" {
		t.Fatalf("unexpected vendor: %+v", created)
	}
	second, err := f.svc.Create(ctx, "v2", "Other Shop", "", "other@example.com", "", "")
	if err != nil {
		t.Fatal(err)
	}

	got, err := f.svc.Get(ctx, created.ID)
	if err != nil || got.ID != created.ID {
		t.Fatalf("Get: %v %+v", err, got)
	}

	vendors, total, page, size, err := f.svc.List(ctx, 1, 1, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if total != 2 || len(vendors) != 1 || page != 1 || size != 1 {
		t.Fatalf("List: total=%d len=%d page=%d size=%d", total, len(vendors), page, size)
	}
	if _, total, _, _, err := f.svc.List(ctx, 1, 20, "", "shop"); err != nil || total != 2 && total != 1 {
		t.Fatalf("query filter: err=%v total=%d", err, total)
	}
	if _, _, _, _, err := f.svc.List(ctx, 1, 20, "unknown", ""); !errors.Is(err, errs.ErrInvalidArgument) {
		t.Fatalf("invalid status filter err = %v, want InvalidArgument", err)
	}

	newName := "Updated Shop"
	approved := "approved"
	updated, err := f.svc.Update(ctx, created.ID, &newName, nil, nil, nil, nil, &approved)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Name != newName || updated.Status != "approved" {
		t.Fatalf("update not applied: %+v", updated)
	}
	if _, total, _, _, err := f.svc.List(ctx, 1, 20, "approved", ""); err != nil || total != 1 {
		t.Fatalf("status filter: err=%v total=%d", err, total)
	}
	badStatus := "deleted"
	if _, err := f.svc.Update(ctx, created.ID, nil, nil, nil, nil, nil, &badStatus); !errors.Is(err, errs.ErrInvalidArgument) {
		t.Fatalf("invalid status update err = %v, want InvalidArgument", err)
	}

	if err := f.svc.Delete(ctx, created.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := f.svc.Get(ctx, created.ID); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("Get after delete err = %v, want NotFound", err)
	}
	if err := f.svc.Delete(ctx, created.ID); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("second delete err = %v, want NotFound", err)
	}
	_, total, _, _, err = f.svc.List(ctx, 1, 20, "", "")
	if err != nil || total != 1 {
		t.Fatalf("soft-deleted vendor listed: err=%v total=%d", err, total)
	}
	if _, err := f.svc.Get(ctx, second.ID); err != nil {
		t.Fatalf("second vendor get: %v", err)
	}

	if _, err := f.svc.Create(context.Background(), "v3", "No Claims", "", "no@example.com", "", ""); !errors.Is(err, errs.ErrUnauthenticated) {
		t.Fatalf("missing claims err = %v, want Unauthenticated", err)
	}
	if _, _, _, _, err := f.svc.List(context.Background(), 1, 20, "", ""); !errors.Is(err, errs.ErrUnauthenticated) {
		t.Fatalf("list missing claims err = %v, want Unauthenticated", err)
	}
}

func TestVendorOwnershipBoundaries(t *testing.T) {
	f := newFixture(t)
	managerCtx := claimsCtx("manager", "manager-1")
	vendorCtx := claimsCtx("vendor", "v1")

	other, err := f.svc.Create(managerCtx, "v2", "Other Shop", "", "other@example.com", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Create(vendorCtx, "v2", "Fake Shop", "", "fake@example.com", "", ""); !errors.Is(err, errs.ErrPermissionDenied) {
		t.Fatalf("create for another owner err = %v, want PermissionDenied", err)
	}
	own, err := f.svc.Create(vendorCtx, "v1", "Own Shop", "", "own@example.com", "", "")
	if err != nil {
		t.Fatalf("create own profile: %v", err)
	}

	if _, err := f.svc.Get(vendorCtx, other.ID); !errors.Is(err, errs.ErrPermissionDenied) {
		t.Fatalf("get other err = %v, want PermissionDenied", err)
	}
	updatedName := "Hacked"
	if _, err := f.svc.Update(vendorCtx, other.ID, &updatedName, nil, nil, nil, nil, nil); !errors.Is(err, errs.ErrPermissionDenied) {
		t.Fatalf("update other err = %v, want PermissionDenied", err)
	}
	if err := f.svc.Delete(vendorCtx, other.ID); !errors.Is(err, errs.ErrPermissionDenied) {
		t.Fatalf("delete other err = %v, want PermissionDenied", err)
	}

	vendors, total, _, _, err := f.svc.List(vendorCtx, 1, 20, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(vendors) != 1 || vendors[0].OwnerUserID != "v1" {
		t.Fatalf("vendor list must contain only own records: total=%d vendors=%+v", total, vendors)
	}

	ownName := "Own Updated"
	if _, err := f.svc.Update(vendorCtx, own.ID, &ownName, nil, nil, nil, nil, nil); err != nil {
		t.Fatalf("update own profile: %v", err)
	}
	selfApprove := "approved"
	if _, err := f.svc.Update(vendorCtx, own.ID, nil, nil, nil, nil, nil, &selfApprove); !errors.Is(err, errs.ErrPermissionDenied) {
		t.Fatalf("vendor status change err = %v, want PermissionDenied", err)
	}
	if _, err := f.svc.Update(managerCtx, own.ID, nil, nil, nil, nil, nil, &selfApprove); err != nil {
		t.Fatalf("manager status change: %v", err)
	}
	if _, err := f.svc.Get(managerCtx, other.ID); err != nil {
		t.Fatalf("manager get err = %v", err)
	}
}

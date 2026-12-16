package service_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	commondb "talabat/common/db"
	"talabat/common/errs"
	commonjwt "talabat/common/jwt"
	"talabat/services/customer/internal/repository"
	"talabat/services/customer/internal/service"

	jwtlib "github.com/golang-jwt/jwt/v5"
)

type fixture struct {
	repo *repository.GormRepository
	svc  *service.CustomerService
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	database, err := commondb.Open(commondb.Config{
		Driver: "sqlite",
		DSN:    filepath.Join(t.TempDir(), "customer.db"),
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

func TestCustomerCRUDAndValidation(t *testing.T) {
	f := newFixture(t)
	ctx := claimsCtx("manager", "manager-1")

	invalid := []struct {
		name                       string
		userID, first, last, email string
	}{
		{"empty user id", "", "Ali", "Hassan", "ali@example.com"},
		{"invalid email", "u1", "Ali", "Hassan", "bad-email"},
		{"empty first name", "u1", " ", "Hassan", "ali@example.com"},
		{"empty last name", "u1", "Ali", "", "ali@example.com"},
	}
	for _, test := range invalid {
		t.Run(test.name, func(t *testing.T) {
			_, err := f.svc.Create(ctx, test.userID, test.first, test.last, test.email, "", "")
			if !errors.Is(err, errs.ErrInvalidArgument) {
				t.Fatalf("err = %v, want InvalidArgument", err)
			}
		})
	}

	created, err := f.svc.Create(ctx, "u1", " Ali ", " Hassan ", " Ali@Example.com ", "123", "Cairo")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.Email != "ali@example.com" || created.FirstName != "Ali" || !created.Active {
		t.Fatalf("unexpected customer: %+v", created)
	}
	if _, err := f.svc.Create(ctx, "u2", "Sara", "Adel", "sara@example.com", "", ""); err != nil {
		t.Fatal(err)
	}

	got, err := f.svc.Get(ctx, created.ID)
	if err != nil || got.ID != created.ID {
		t.Fatalf("Get: %v %+v", err, got)
	}

	customers, total, page, size, err := f.svc.List(ctx, 1, 1, "", false)
	if err != nil {
		t.Fatal(err)
	}
	if total != 2 || len(customers) != 1 || page != 1 || size != 1 {
		t.Fatalf("List: total=%d len=%d page=%d size=%d", total, len(customers), page, size)
	}

	_, total, _, _, err = f.svc.List(ctx, 1, 20, "ali", false)
	if err != nil || total != 1 {
		t.Fatalf("query filter: err=%v total=%d", err, total)
	}

	newFirst := "Ahmad"
	inactive := false
	updated, err := f.svc.Update(ctx, created.ID, &newFirst, nil, nil, nil, nil, &inactive)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.FirstName != newFirst || updated.Active {
		t.Fatalf("update not applied: %+v", updated)
	}

	_, total, _, _, err = f.svc.List(ctx, 1, 20, "", true)
	if err != nil || total != 1 {
		t.Fatalf("active filter: err=%v total=%d", err, total)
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
	_, total, _, _, err = f.svc.List(ctx, 1, 20, "", false)
	if err != nil || total != 1 {
		t.Fatalf("soft-deleted customer listed: err=%v total=%d", err, total)
	}

	if _, err := f.svc.Create(context.Background(), "u3", "No", "Claims", "no@example.com", "", ""); !errors.Is(err, errs.ErrUnauthenticated) {
		t.Fatalf("missing claims err = %v, want Unauthenticated", err)
	}
	if _, _, _, _, err := f.svc.List(context.Background(), 1, 20, "", false); !errors.Is(err, errs.ErrUnauthenticated) {
		t.Fatalf("list missing claims err = %v, want Unauthenticated", err)
	}
}

func TestCustomerOwnershipBoundaries(t *testing.T) {
	f := newFixture(t)
	managerCtx := claimsCtx("manager", "manager-1")
	customerCtx := claimsCtx("customer", "u1")

	other, err := f.svc.Create(managerCtx, "u2", "Other", "User", "other@example.com", "", "")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := f.svc.Create(customerCtx, "u2", "Fake", "User", "fake@example.com", "", ""); !errors.Is(err, errs.ErrPermissionDenied) {
		t.Fatalf("create for another user err = %v, want PermissionDenied", err)
	}

	own, err := f.svc.Create(customerCtx, "u1", "Own", "User", "own@example.com", "", "")
	if err != nil {
		t.Fatalf("create own profile: %v", err)
	}

	if _, err := f.svc.Get(customerCtx, other.ID); !errors.Is(err, errs.ErrPermissionDenied) {
		t.Fatalf("get other err = %v, want PermissionDenied", err)
	}
	updated := "Hacked"
	if _, err := f.svc.Update(customerCtx, other.ID, &updated, nil, nil, nil, nil, nil); !errors.Is(err, errs.ErrPermissionDenied) {
		t.Fatalf("update other err = %v, want PermissionDenied", err)
	}
	if err := f.svc.Delete(customerCtx, other.ID); !errors.Is(err, errs.ErrPermissionDenied) {
		t.Fatalf("delete other err = %v, want PermissionDenied", err)
	}

	customers, total, _, _, err := f.svc.List(customerCtx, 1, 20, "", false)
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(customers) != 1 || customers[0].UserID != "u1" {
		t.Fatalf("customer list must contain only own records: total=%d customers=%+v", total, customers)
	}

	if _, err := f.svc.Get(customerCtx, own.ID); err != nil {
		t.Fatalf("get own err = %v", err)
	}
	if _, err := f.svc.Update(customerCtx, own.ID, &updated, nil, nil, nil, nil, nil); err != nil {
		t.Fatalf("update own err = %v", err)
	}
	if _, err := f.svc.Get(managerCtx, other.ID); err != nil {
		t.Fatalf("manager get err = %v", err)
	}
}

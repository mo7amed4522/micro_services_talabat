package service_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	commondb "talabat/common/db"
	"talabat/common/errs"
	commonjwt "talabat/common/jwt"
	"talabat/services/employee/internal/repository"
	"talabat/services/employee/internal/service"

	jwtlib "github.com/golang-jwt/jwt/v5"
)

type fixture struct {
	repo *repository.GormRepository
	svc  *service.EmployeeService
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	database, err := commondb.Open(commondb.Config{
		Driver: "sqlite",
		DSN:    filepath.Join(t.TempDir(), "employee.db"),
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

func TestEmployeeCRUDAndValidation(t *testing.T) {
	f := newFixture(t)
	ctx := claimsCtx("manager", "manager-1")

	invalid := []struct {
		name                 string
		first, last, email   string
		department, position string
	}{
		{"invalid email", "Ali", "Hassan", "bad-email", "", ""},
		{"empty first name", " ", "Hassan", "ali@example.com", "", ""},
		{"empty last name", "Ali", "", "ali@example.com", "", ""},
		{"department too long", "Ali", "Hassan", "ali@example.com", string(make([]byte, 40)), ""},
	}
	for _, test := range invalid {
		t.Run(test.name, func(t *testing.T) {
			_, err := f.svc.Create(ctx, test.first, test.last, test.email, "", test.department, test.position)
			if !errors.Is(err, errs.ErrInvalidArgument) {
				t.Fatalf("err = %v, want InvalidArgument", err)
			}
		})
	}

	created, err := f.svc.Create(ctx, " Ali ", " Hassan ", " Ali@Example.com ", "123", "dept-1", " Engineer ")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.Email != "ali@example.com" || created.FirstName != "Ali" || created.Position != "Engineer" || created.UserID != "manager-1" || !created.Active {
		t.Fatalf("unexpected employee: %+v", created)
	}
	if _, err := f.svc.Create(ctx, "Sara", "Adel", "sara@example.com", "", "dept-2", "Designer"); err != nil {
		t.Fatal(err)
	}

	got, err := f.svc.Get(ctx, created.ID)
	if err != nil || got.ID != created.ID {
		t.Fatalf("Get: %v %+v", err, got)
	}

	employees, total, page, size, err := f.svc.List(ctx, 1, 1, "", false)
	if err != nil {
		t.Fatal(err)
	}
	if total != 2 || len(employees) != 1 || page != 1 || size != 1 {
		t.Fatalf("List: total=%d len=%d page=%d size=%d", total, len(employees), page, size)
	}

	_, total, _, _, err = f.svc.List(ctx, 1, 20, "dept-1", false)
	if err != nil || total != 1 {
		t.Fatalf("department filter: err=%v total=%d", err, total)
	}

	newFirst := "Ahmad"
	inactive := false
	updated, err := f.svc.Update(ctx, created.ID, &newFirst, nil, nil, nil, nil, nil, &inactive)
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
		t.Fatalf("soft-deleted employee listed: err=%v total=%d", err, total)
	}

	if _, err := f.svc.Create(context.Background(), "No", "Claims", "no@example.com", "", "", ""); !errors.Is(err, errs.ErrUnauthenticated) {
		t.Fatalf("missing claims err = %v, want Unauthenticated", err)
	}
	if _, _, _, _, err := f.svc.List(context.Background(), 1, 20, "", false); !errors.Is(err, errs.ErrUnauthenticated) {
		t.Fatalf("list missing claims err = %v, want Unauthenticated", err)
	}
}

func TestEmployeeOwnershipBoundaries(t *testing.T) {
	f := newFixture(t)
	managerCtx := claimsCtx("manager", "manager-1")
	employeeCtx := claimsCtx("employee", "e1")

	other, err := f.svc.Create(managerCtx, "Other", "User", "other@example.com", "", "", "")
	if err != nil {
		t.Fatal(err)
	}

	own, err := f.svc.Create(employeeCtx, "Own", "User", "own@example.com", "", "dept-1", "")
	if err != nil {
		t.Fatalf("create own profile: %v", err)
	}

	if _, err := f.svc.Get(employeeCtx, other.ID); !errors.Is(err, errs.ErrPermissionDenied) {
		t.Fatalf("get other err = %v, want PermissionDenied", err)
	}
	updated := "Hacked"
	if _, err := f.svc.Update(employeeCtx, other.ID, &updated, nil, nil, nil, nil, nil, nil); !errors.Is(err, errs.ErrPermissionDenied) {
		t.Fatalf("update other err = %v, want PermissionDenied", err)
	}
	if err := f.svc.Delete(employeeCtx, other.ID); !errors.Is(err, errs.ErrPermissionDenied) {
		t.Fatalf("delete other err = %v, want PermissionDenied", err)
	}

	employees, total, _, _, err := f.svc.List(employeeCtx, 1, 20, "", false)
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(employees) != 1 || employees[0].UserID != "e1" {
		t.Fatalf("employee list must contain only own records: total=%d employees=%+v", total, employees)
	}

	if _, err := f.svc.Update(employeeCtx, own.ID, &updated, nil, nil, nil, nil, nil, nil); err != nil {
		t.Fatalf("update own err = %v", err)
	}
	inactive := false
	if _, err := f.svc.Update(employeeCtx, own.ID, nil, nil, nil, nil, nil, nil, &inactive); !errors.Is(err, errs.ErrPermissionDenied) {
		t.Fatalf("employee changing own active err = %v, want PermissionDenied", err)
	}
	if _, err := f.svc.Update(managerCtx, own.ID, nil, nil, nil, nil, nil, nil, &inactive); err != nil {
		t.Fatalf("manager changing active err = %v", err)
	}
	if _, err := f.svc.Get(managerCtx, other.ID); err != nil {
		t.Fatalf("manager get err = %v", err)
	}
}

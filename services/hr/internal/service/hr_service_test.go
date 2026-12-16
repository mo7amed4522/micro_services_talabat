package service_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	commondb "talabat/common/db"
	"talabat/common/errs"
	commonjwt "talabat/common/jwt"
	"talabat/services/hr/internal/repository"
	"talabat/services/hr/internal/service"

	jwtlib "github.com/golang-jwt/jwt/v5"
)

type fixture struct {
	repo *repository.GormRepository
	svc  *service.HRService
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	database, err := commondb.Open(commondb.Config{
		Driver: "sqlite",
		DSN:    filepath.Join(t.TempDir(), "hr.db"),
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

func TestLeaveRequestCRUDAndValidation(t *testing.T) {
	f := newFixture(t)
	ctx := claimsCtx("manager", "manager-1")

	invalid := []struct {
		label, employeeID, leaveType string
		start, end                   int64
		reason                       string
	}{
		{"empty employee id", "", "annual", 100, 200, ""},
		{"invalid type", "emp-1", "holiday", 100, 200, ""},
		{"missing start date", "emp-1", "annual", 0, 200, ""},
		{"end before start", "emp-1", "annual", 200, 100, ""},
		{"reason too long", "emp-1", "annual", 100, 200, string(make([]byte, 1100))},
	}
	for _, test := range invalid {
		t.Run(test.label, func(t *testing.T) {
			_, err := f.svc.Create(ctx, test.employeeID, test.leaveType, test.start, test.end, test.reason)
			if !errors.Is(err, errs.ErrInvalidArgument) {
				t.Fatalf("err = %v, want InvalidArgument", err)
			}
		})
	}

	created, err := f.svc.Create(ctx, " emp-1 ", " Annual ", 1000, 2000, " Family trip ")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.Type != "annual" || created.Status != "pending" || created.Reason != "Family trip" || created.EmployeeID != "emp-1" {
		t.Fatalf("unexpected leave request: %+v", created)
	}
	if _, err := f.svc.Create(ctx, "emp-2", "sick", 3000, 3000, ""); err != nil {
		t.Fatal(err)
	}

	got, err := f.svc.Get(ctx, created.ID)
	if err != nil || got.ID != created.ID {
		t.Fatalf("Get: %v %+v", err, got)
	}

	requests, total, page, size, err := f.svc.List(ctx, 1, 1, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if total != 2 || len(requests) != 1 || page != 1 || size != 1 {
		t.Fatalf("List: total=%d len=%d page=%d size=%d", total, len(requests), page, size)
	}
	_, total, _, _, err = f.svc.List(ctx, 1, 20, "emp-1", "")
	if err != nil || total != 1 {
		t.Fatalf("employee filter: err=%v total=%d", err, total)
	}
	if _, _, _, _, err := f.svc.List(ctx, 1, 20, "", "unknown"); !errors.Is(err, errs.ErrInvalidArgument) {
		t.Fatalf("invalid status filter err = %v, want InvalidArgument", err)
	}

	approved := "approved"
	updated, err := f.svc.Update(ctx, created.ID, nil, nil, nil, nil, &approved)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Status != "approved" {
		t.Fatalf("status not updated: %+v", updated)
	}
	_, total, _, _, err = f.svc.List(ctx, 1, 20, "", "approved")
	if err != nil || total != 1 {
		t.Fatalf("status filter: err=%v total=%d", err, total)
	}

	newEnd := int64(500)
	if _, err := f.svc.Update(ctx, created.ID, nil, nil, &newEnd, nil, nil); !errors.Is(err, errs.ErrInvalidArgument) {
		t.Fatalf("end before start on update err = %v, want InvalidArgument", err)
	}
	newReason := "Updated"
	newStart := int64(1500)
	newEnd = 2500
	updated, err = f.svc.Update(ctx, created.ID, nil, &newStart, &newEnd, &newReason, nil)
	if err != nil {
		t.Fatalf("Update dates: %v", err)
	}
	if updated.StartDate != newStart || updated.EndDate != newEnd || updated.Reason != newReason {
		t.Fatalf("dates not updated: %+v", updated)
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
		t.Fatalf("soft-deleted request listed: err=%v total=%d", err, total)
	}

	if _, err := f.svc.Create(context.Background(), "emp-3", "annual", 100, 200, ""); !errors.Is(err, errs.ErrUnauthenticated) {
		t.Fatalf("missing claims err = %v, want Unauthenticated", err)
	}
	if _, _, _, _, err := f.svc.List(context.Background(), 1, 20, "", ""); !errors.Is(err, errs.ErrUnauthenticated) {
		t.Fatalf("list missing claims err = %v, want Unauthenticated", err)
	}
}

func TestLeaveRequestStatusBoundaries(t *testing.T) {
	f := newFixture(t)
	managerCtx := claimsCtx("manager", "manager-1")
	employeeCtx := claimsCtx("employee", "emp-1")

	created, err := f.svc.Create(employeeCtx, "emp-1", "annual", 100, 200, "")
	if err != nil {
		t.Fatal(err)
	}

	approved := "approved"
	if _, err := f.svc.Update(employeeCtx, created.ID, nil, nil, nil, nil, &approved); !errors.Is(err, errs.ErrPermissionDenied) {
		t.Fatalf("employee approve err = %v, want PermissionDenied", err)
	}
	rejected := "rejected"
	if _, err := f.svc.Update(employeeCtx, created.ID, nil, nil, nil, nil, &rejected); !errors.Is(err, errs.ErrPermissionDenied) {
		t.Fatalf("employee reject err = %v, want PermissionDenied", err)
	}
	cancelled := "cancelled"
	if _, err := f.svc.Update(employeeCtx, created.ID, nil, nil, nil, nil, &cancelled); err != nil {
		t.Fatalf("employee cancel own request err = %v", err)
	}
	if _, err := f.svc.Update(managerCtx, created.ID, nil, nil, nil, nil, &approved); err != nil {
		t.Fatalf("manager approve err = %v", err)
	}
}

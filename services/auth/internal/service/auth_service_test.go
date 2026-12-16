package service_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	commondb "talabat/common/db"
	"talabat/common/errs"
	commonjwt "talabat/common/jwt"
	"talabat/services/auth/internal/repository"
	"talabat/services/auth/internal/service"

	"golang.org/x/crypto/bcrypt"
)

type fixture struct {
	repo   *repository.GormRepository
	svc    *service.AuthService
	tokens *commonjwt.Manager
}

func newFixture(t *testing.T, accessTTL, refreshTTL time.Duration) fixture {
	t.Helper()
	database, err := commondb.Open(commondb.Config{
		Driver: "sqlite",
		DSN:    filepath.Join(t.TempDir(), "auth.db"),
	})
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	if err := repository.Migrate(database); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	repo := repository.New(database)
	tokens := commonjwt.New("test-secret-value", "talabat", accessTTL, refreshTTL)
	svc := service.New(repo, tokens, service.Config{AccessTTL: accessTTL, RefreshTTL: refreshTTL})
	return fixture{repo: repo, svc: svc, tokens: tokens}
}

func TestCreateUserValidation(t *testing.T) {
	f := newFixture(t, 15*time.Minute, 168*time.Hour)
	ctx := context.Background()
	tests := []struct {
		name     string
		email    string
		password string
		role     string
	}{
		{"invalid email", "not-an-email", "password123", "customer"},
		{"email missing domain dot", "user@localhost", "password123", "customer"},
		{"short password", "user@example.com", "short", "customer"},
		{"empty role", "user@example.com", "password123", "  "},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := f.svc.CreateUser(ctx, test.email, test.password, test.role)
			if !errors.Is(err, errs.ErrInvalidArgument) {
				t.Fatalf("err = %v, want InvalidArgument", err)
			}
		})
	}
}

func TestCreateUserNormalizesEmailAndHashesPassword(t *testing.T) {
	f := newFixture(t, 15*time.Minute, 168*time.Hour)
	ctx := context.Background()

	user, err := f.svc.CreateUser(ctx, "  User@Example.COM ", "password123", " customer ")
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	if user.Email != "user@example.com" {
		t.Fatalf("email = %q, want normalized", user.Email)
	}
	if user.Role != "customer" {
		t.Fatalf("role = %q, want customer", user.Role)
	}
	if !user.Active {
		t.Fatal("new user must be active")
	}

	stored, err := f.repo.GetUserByID(ctx, user.ID)
	if err != nil {
		t.Fatalf("GetUserByID: %v", err)
	}
	if stored.PasswordHash == "password123" || stored.PasswordHash == "" {
		t.Fatal("raw password must never be stored")
	}
	if bcrypt.CompareHashAndPassword([]byte(stored.PasswordHash), []byte("password123")) != nil {
		t.Fatal("stored hash does not match password")
	}
}

func TestCreateUserDuplicateEmail(t *testing.T) {
	f := newFixture(t, 15*time.Minute, 168*time.Hour)
	ctx := context.Background()
	if _, err := f.svc.CreateUser(ctx, "user@example.com", "password123", "customer"); err != nil {
		t.Fatal(err)
	}
	_, err := f.svc.CreateUser(ctx, "USER@example.com", "password456", "customer")
	if !errors.Is(err, errs.ErrAlreadyExists) {
		t.Fatalf("err = %v, want AlreadyExists", err)
	}
}

func TestGetListUpdateDeleteUsers(t *testing.T) {
	f := newFixture(t, 15*time.Minute, 168*time.Hour)
	ctx := context.Background()

	first, err := f.svc.CreateUser(ctx, "one@example.com", "password123", "customer")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.CreateUser(ctx, "two@example.com", "password123", "customer"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.CreateUser(ctx, "three@example.com", "password123", "manager"); err != nil {
		t.Fatal(err)
	}

	users, total, page, size, err := f.svc.ListUsers(ctx, 1, 2, "")
	if err != nil {
		t.Fatalf("ListUsers: %v", err)
	}
	if total != 3 || len(users) != 2 || page != 1 || size != 2 {
		t.Fatalf("got total=%d len=%d page=%d size=%d", total, len(users), page, size)
	}

	users, total, _, _, err = f.svc.ListUsers(ctx, 2, 2, "")
	if err != nil {
		t.Fatal(err)
	}
	if total != 3 || len(users) != 1 {
		t.Fatalf("second page: total=%d len=%d", total, len(users))
	}

	_, total, _, _, err = f.svc.ListUsers(ctx, 0, 500, "customer")
	if err != nil {
		t.Fatal(err)
	}
	if total != 2 {
		t.Fatalf("role filter total = %d, want 2", total)
	}

	_, _, page, size, err = f.svc.ListUsers(ctx, 0, -5, "")
	if err != nil {
		t.Fatal(err)
	}
	if page != 1 || size != 20 {
		t.Fatalf("page normalization = (%d, %d), want (1, 20)", page, size)
	}

	newEmail := "renamed@example.com"
	newRole := "admin"
	inactive := false
	updated, err := f.svc.UpdateUser(ctx, first.ID, &newEmail, &newRole, &inactive)
	if err != nil {
		t.Fatalf("UpdateUser: %v", err)
	}
	if updated.Email != newEmail || updated.Role != newRole || updated.Active {
		t.Fatalf("update not applied: %+v", updated)
	}

	duplicateEmail := "two@example.com"
	if _, err := f.svc.UpdateUser(ctx, first.ID, &duplicateEmail, nil, nil); !errors.Is(err, errs.ErrAlreadyExists) {
		t.Fatalf("duplicate update err = %v, want AlreadyExists", err)
	}

	if err := f.svc.DeleteUser(ctx, first.ID); err != nil {
		t.Fatalf("DeleteUser: %v", err)
	}
	if _, err := f.svc.GetUser(ctx, first.ID); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("GetUser after delete err = %v, want NotFound", err)
	}
	if err := f.svc.DeleteUser(ctx, first.ID); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("second delete err = %v, want NotFound", err)
	}
	_, total, _, _, err = f.svc.ListUsers(ctx, 1, 20, "")
	if err != nil {
		t.Fatal(err)
	}
	if total != 2 {
		t.Fatalf("soft-deleted user must not be listed, total = %d", total)
	}
}

func TestLoginAndValidateToken(t *testing.T) {
	f := newFixture(t, 15*time.Minute, 168*time.Hour)
	ctx := context.Background()

	user, err := f.svc.CreateUser(ctx, "user@example.com", "password123", "customer")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := f.svc.Login(ctx, "user@example.com", "wrong-password"); !errors.Is(err, errs.ErrUnauthenticated) {
		t.Fatalf("wrong password err = %v, want Unauthenticated", err)
	}
	if _, err := f.svc.Login(ctx, "missing@example.com", "password123"); !errors.Is(err, errs.ErrUnauthenticated) {
		t.Fatalf("missing user err = %v, want Unauthenticated", err)
	}

	pair, err := f.svc.Login(ctx, "user@example.com", "password123")
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if pair.AccessToken == "" || pair.RefreshToken == "" || pair.ExpiresIn != 900 {
		t.Fatalf("unexpected token pair: %+v", pair)
	}

	claims, err := f.tokens.Verify(pair.AccessToken)
	if err != nil {
		t.Fatalf("verify access token: %v", err)
	}
	if claims.RegisteredClaims.Subject != user.ID || claims.Role != "customer" || claims.Scope != "api" {
		t.Fatalf("unexpected claims: %+v", claims)
	}
	if claims.RegisteredClaims.Issuer != "talabat" || claims.RegisteredClaims.IssuedAt == nil ||
		claims.RegisteredClaims.ExpiresAt == nil || claims.JTI == "" {
		t.Fatalf("required claims missing: %+v", claims.RegisteredClaims)
	}

	validation := f.svc.ValidateToken(pair.AccessToken)
	if !validation.Valid || validation.UserID != user.ID || validation.Role != "customer" || validation.Scope != "api" {
		t.Fatalf("unexpected validation: %+v", validation)
	}

	inactive := false
	if _, err := f.svc.UpdateUser(ctx, user.ID, nil, nil, &inactive); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Login(ctx, "user@example.com", "password123"); !errors.Is(err, errs.ErrUnauthenticated) {
		t.Fatalf("inactive login err = %v, want Unauthenticated", err)
	}
}

func TestValidateTokenRejectsBadSignatureIssuerAndExpiry(t *testing.T) {
	f := newFixture(t, 15*time.Minute, 168*time.Hour)
	ctx := context.Background()
	user, err := f.svc.CreateUser(ctx, "user@example.com", "password123", "customer")
	if err != nil {
		t.Fatal(err)
	}

	otherSecret := commonjwt.New("different-secret", "talabat", time.Minute, time.Hour)
	badSignature, err := otherSecret.SignAccess(user.ID, "customer", "api", "jti-1")
	if err != nil {
		t.Fatal(err)
	}
	wrongIssuerManager := commonjwt.New("test-secret-value", "other-issuer", time.Minute, time.Hour)
	wrongIssuer, err := wrongIssuerManager.SignAccess(user.ID, "customer", "api", "jti-2")
	if err != nil {
		t.Fatal(err)
	}
	expired, err := f.tokens.Sign(user.ID, "customer", "api", "jti-3", -time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	for name, token := range map[string]string{
		"bad signature": badSignature,
		"wrong issuer":  wrongIssuer,
		"expired":       expired,
		"garbage":       "not-a-jwt",
	} {
		t.Run(name, func(t *testing.T) {
			if result := f.svc.ValidateToken(token); result.Valid {
				t.Fatalf("token must be invalid: %+v", result)
			}
		})
	}
}

func TestRefreshTokenRotation(t *testing.T) {
	f := newFixture(t, 15*time.Minute, 168*time.Hour)
	ctx := context.Background()
	if _, err := f.svc.CreateUser(ctx, "user@example.com", "password123", "customer"); err != nil {
		t.Fatal(err)
	}
	first, err := f.svc.Login(ctx, "user@example.com", "password123")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := f.svc.RefreshToken(ctx, first.AccessToken); !errors.Is(err, errs.ErrUnauthenticated) {
		t.Fatalf("access token as refresh err = %v, want Unauthenticated", err)
	}

	second, err := f.svc.RefreshToken(ctx, first.RefreshToken)
	if err != nil {
		t.Fatalf("RefreshToken: %v", err)
	}
	if second.RefreshToken == first.RefreshToken || second.AccessToken == "" {
		t.Fatal("refresh must rotate tokens")
	}

	if _, err := f.svc.RefreshToken(ctx, first.RefreshToken); !errors.Is(err, errs.ErrUnauthenticated) {
		t.Fatalf("reused refresh err = %v, want Unauthenticated", err)
	}
	if result := f.svc.ValidateToken(second.AccessToken); !result.Valid {
		t.Fatal("new access token must be valid")
	}
}

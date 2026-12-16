package service_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	commondb "talabat/common/db"
	"talabat/common/errs"
	commonjwt "talabat/common/jwt"
	"talabat/services/content/internal/repository"
	"talabat/services/content/internal/service"

	jwtlib "github.com/golang-jwt/jwt/v5"
)

type fixture struct {
	repo *repository.GormRepository
	svc  *service.ContentService
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	database, err := commondb.Open(commondb.Config{
		Driver: "sqlite",
		DSN:    filepath.Join(t.TempDir(), "content.db"),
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

func TestContentCRUDValidationAndPagination(t *testing.T) {
	f := newFixture(t)
	ctx := claimsCtx("editor", "editor-1")

	invalid := []struct {
		label, slug, title, body string
	}{
		{"empty slug", "", "Hello", ""},
		{"empty title", "my-post", "", ""},
		{"slug too long", string(make([]byte, 130)), "Hello", ""},
		{"title too long", "my-post", string(make([]byte, 300)), ""},
		{"body too long", "my-post", "Hello", string(make([]byte, 10001))},
	}
	for _, test := range invalid {
		t.Run(test.label, func(t *testing.T) {
			_, err := f.svc.CreateContent(ctx, test.slug, test.title, test.body, "editor-1")
			if !errors.Is(err, errs.ErrInvalidArgument) {
				t.Fatalf("err = %v, want InvalidArgument", err)
			}
		})
	}

	created, err := f.svc.CreateContent(ctx, "my-first-post", "My First Post", "Hello world", "editor-1")
	if err != nil {
		t.Fatalf("CreateContent: %v", err)
	}
	if created.Status != "draft" || created.AuthorID != "editor-1" {
		t.Fatalf("unexpected content: %+v", created)
	}

	got, err := f.svc.GetContent(ctx, created.ID)
	if err != nil || got.ID != created.ID {
		t.Fatalf("GetContent: %v %+v", err, got)
	}

	leads, total, page, size, err := f.svc.ListContents(ctx, 1, 1, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(leads) != 1 || page != 1 || size != 1 {
		t.Fatalf("ListContents: total=%d len=%d page=%d size=%d", total, len(leads), page, size)
	}

	// Publish
	published := "published"
	updated, err := f.svc.UpdateContent(ctx, created.ID, nil, nil, nil, &published, nil)
	if err != nil {
		t.Fatalf("UpdateContent publish: %v", err)
	}
	if updated.Status != "published" {
		t.Fatalf("status not published: %+v", updated)
	}
	if updated.PublishedAt == 0 {
		t.Fatalf("published_at not set after publish")
	}
	_, total, _, _, err = f.svc.ListContents(ctx, 1, 20, "published", "")
	if err != nil || total != 1 {
		t.Fatalf("status filter: err=%v total=%d", err, total)
	}

	// Archive
	archived := "archived"
	updated, err = f.svc.UpdateContent(ctx, created.ID, nil, nil, nil, &archived, nil)
	if err != nil {
		t.Fatalf("UpdateContent archive: %v", err)
	}
	if updated.Status != "archived" {
		t.Fatalf("status not archived: %+v", updated)
	}

	// Soft delete
	if err := f.svc.DeleteContent(ctx, created.ID); err != nil {
		t.Fatalf("DeleteContent: %v", err)
	}
	if _, err := f.svc.GetContent(ctx, created.ID); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("GetContent after delete: err=%v, want NotFound", err)
	}
	if err := f.svc.DeleteContent(ctx, created.ID); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("second DeleteContent: err=%v, want NotFound", err)
	}
	_, total, _, _, err = f.svc.ListContents(ctx, 1, 20, "", "")
	if err != nil || total != 0 {
		t.Fatalf("soft-deleted content listed: err=%v total=%d", err, total)
	}

	if _, err := f.svc.CreateContent(context.Background(), "", "Jane", "Hello", ""); !errors.Is(err, errs.ErrUnauthenticated) {
		t.Fatalf("missing claims: err=%v, want Unauthenticated", err)
	}
}

func TestContentEditorOwnership(t *testing.T) {
	f := newFixture(t)
	editorCtx := claimsCtx("editor", "editor-1")
	otherEditorCtx := claimsCtx("editor", "editor-2")

	// Editor can create content.
	created, err := f.svc.CreateContent(editorCtx, "post-1", "Post One", "Content one", "editor-1")
	if err != nil {
		t.Fatal(err)
	}
	if created.AuthorID != "editor-1" {
		t.Fatalf("author_id = %q, want editor-1", created.AuthorID)
	}

	// Other editor cannot get this content.
	if _, err := f.svc.GetContent(otherEditorCtx, created.ID); !errors.Is(err, errs.ErrPermissionDenied) {
		t.Fatalf("other editor GetContent: err=%v, want PermissionDenied", err)
	}

	// Other editor can list all content.
	_, total, _, _, err := f.svc.ListContents(otherEditorCtx, 1, 20, "", "")
	if err != nil || total != 1 {
		t.Fatalf("other editor list: err=%v total=%d", err, total)
	}

	// Editor can update its own content.
	published := "published"
	updated, err := f.svc.UpdateContent(editorCtx, created.ID, nil, nil, nil, &published, nil)
	if err != nil {
		t.Fatalf("UpdateContent: %v", err)
	}
	if updated.Status != "published" {
		t.Fatalf("status not published: %+v", updated)
	}

	// Editor cannot delete other's content (none).
	if err := f.svc.DeleteContent(editorCtx, "nonexistent"); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("delete nonexistent: err=%v, want NotFound", err)
	}

	if _, err := f.svc.CreateContent(context.Background(), "", "Jane", "Hello", ""); !errors.Is(err, errs.ErrUnauthenticated) {
		t.Fatalf("missing claims: err=%v, want Unauthenticated", err)
	}
}

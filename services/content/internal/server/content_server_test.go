package server_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"talabat/common/authorization"
	commondb "talabat/common/db"
	commonjwt "talabat/common/jwt"
	contentpb "talabat/services/content/api/v1/gen/go"
	"talabat/services/content/internal/repository"
	"talabat/services/content/internal/server"
	"talabat/services/content/internal/service"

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
	client   contentpb.ContentServiceClient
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
		DSN:    filepath.Join(t.TempDir(), "content.db"),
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
		Content:  server.NewContentServiceServer(svc),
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
		client:   contentpb.NewContentServiceClient(conn),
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

func TestContentRPCsRequireAuthAndExactActionPermission(t *testing.T) {
	enforcer := newEnforcer(t, [3]string{"editor", "content", "create"})
	f := newServerFixture(t, enforcer)
	createReq := &contentpb.CreateContentRequest{
		Slug: "my-post", Title: "My Post", Body: "Hello", AuthorId: "editor-1",
	}

	if _, err := f.client.CreateContent(context.Background(), createReq); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("no token: code = %v, want Unauthenticated", status.Code(err))
	}
	if _, err := f.client.CreateContent(bearerCtx("not-a-token"), createReq); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("bad token: code = %v, want Unauthenticated", status.Code(err))
	}

	editorCtx := bearerCtx(f.token(t, "editor-1", "editor"))
	created, err := f.client.CreateContent(editorCtx, createReq)
	if err != nil {
		t.Fatalf("create allowed for editor: %v", err)
	}
	if created.GetStatus() != "draft" {
		t.Fatalf("status = %q, want draft", created.GetStatus())
	}

	// create permission must not grant read, update, or delete.
	if _, err := f.client.GetContent(editorCtx, &contentpb.GetContentRequest{Id: created.GetId()}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("read without read policy: code = %v, want PermissionDenied", status.Code(err))
	}
	if _, err := f.client.GetContentBySlug(editorCtx, &contentpb.GetContentBySlugRequest{Slug: created.GetSlug()}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("read by slug without read policy: code = %v, want PermissionDenied", status.Code(err))
	}
	if _, err := f.client.ListContents(editorCtx, &contentpb.ListContentsRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("list without read policy: code = %v, want PermissionDenied", status.Code(err))
	}
	updated := "published"
	if _, err := f.client.UpdateContent(editorCtx, &contentpb.UpdateContentRequest{Id: created.GetId(), Status: &updated}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("update without update policy: code = %v, want PermissionDenied", status.Code(err))
	}
	if _, err := f.client.DeleteContent(editorCtx, &contentpb.DeleteContentRequest{Id: created.GetId()}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("delete without delete policy: code = %v, want PermissionDenied", status.Code(err))
	}

	viewerCtx := bearerCtx(f.token(t, "viewer-1", "viewer"))
	if _, err := f.client.CreateContent(viewerCtx, createReq); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("viewer create: code = %v, want PermissionDenied", status.Code(err))
	}

	if _, err := enforcer.AddPolicy("editor", "content", "read"); err != nil {
		t.Fatal(err)
	}
	got, err := f.client.GetContent(editorCtx, &contentpb.GetContentRequest{Id: created.GetId()})
	if err != nil {
		t.Fatalf("read allowed after policy grant: %v", err)
	}
	if got.GetTitle() != "My Post" {
		t.Fatalf("title = %q, want My Post", got.GetTitle())
	}
}

func TestContentAuthorizationFailsClosedWithoutEnforcer(t *testing.T) {
	f := newServerFixture(t, nil)
	editorCtx := bearerCtx(f.token(t, "editor-1", "editor"))
	_, err := f.client.CreateContent(editorCtx, &contentpb.CreateContentRequest{
		Slug: "my-post", Title: "My Post",
	})
	if status.Code(err) != codes.Unavailable {
		t.Fatalf("code = %v, want Unavailable", status.Code(err))
	}
}

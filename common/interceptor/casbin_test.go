package interceptor

import (
	"context"
	"testing"

	commonjwt "talabat/common/jwt"

	"github.com/casbin/casbin/v2"
	"github.com/casbin/casbin/v2/model"
	jwtlib "github.com/golang-jwt/jwt/v5"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestCasbinRequiresActionPermission(t *testing.T) {
	enforcer := newTestEnforcer(t)
	if _, err := enforcer.AddPolicy("admin", "product", "create"); err != nil {
		t.Fatal(err)
	}
	claims := &commonjwt.Claims{
		RegisteredClaims: jwtlib.RegisteredClaims{Subject: "user-1"},
		Role:             "admin",
	}
	ctx := commonjwt.WithClaims(context.Background(), claims)
	interceptor := Casbin(enforcer)
	for _, test := range []struct {
		method  string
		allowed bool
	}{
		{"/talabat.product.v1.ProductService/CreateProduct", true},
		{"/talabat.product.v1.ProductService/UpdateProduct", false},
		{"/talabat.product.v1.ProductService/DeleteProduct", false},
	} {
		called := false
		_, err := interceptor(ctx, nil, &grpc.UnaryServerInfo{FullMethod: test.method}, func(context.Context, any) (any, error) {
			called = true
			return nil, nil
		})
		if test.allowed && err != nil {
			t.Errorf("%s unexpectedly denied: %v", test.method, err)
		}
		if !test.allowed && status.Code(err) != codes.PermissionDenied {
			t.Errorf("%s status = %v, want PermissionDenied", test.method, status.Code(err))
		}
		if called != test.allowed {
			t.Errorf("%s handler called = %t, want %t", test.method, called, test.allowed)
		}
	}
}

func TestCasbinFailsClosedWhenUnconfigured(t *testing.T) {
	interceptor := Casbin(nil)
	_, err := interceptor(context.Background(), nil, &grpc.UnaryServerInfo{FullMethod: "/talabat.product.v1.ProductService/CreateProduct"}, func(context.Context, any) (any, error) {
		t.Fatal("handler must not run when authorization is unavailable")
		return nil, nil
	})
	if status.Code(err) != codes.Unavailable {
		t.Fatalf("status = %v, want Unavailable", status.Code(err))
	}
}

func TestMutationCannotBeAddedToPublicAllowlist(t *testing.T) {
	interceptor := Casbin(nil, "/talabat.product.v1.ProductService/DeleteProduct")
	_, err := interceptor(context.Background(), nil, &grpc.UnaryServerInfo{FullMethod: "/talabat.product.v1.ProductService/DeleteProduct"}, func(context.Context, any) (any, error) {
		t.Fatal("public allowlist must not bypass mutation authorization")
		return nil, nil
	})
	if status.Code(err) != codes.PermissionDenied {
		t.Fatalf("status = %v, want PermissionDenied", status.Code(err))
	}
}

func TestAuthFailsClosedWhenUnconfigured(t *testing.T) {
	interceptor := Auth(nil)
	_, err := interceptor(context.Background(), nil, &grpc.UnaryServerInfo{FullMethod: "/talabat.product.v1.ProductService/CreateProduct"}, func(context.Context, any) (any, error) {
		t.Fatal("handler must not run when authentication is unavailable")
		return nil, nil
	})
	if status.Code(err) != codes.Unavailable {
		t.Fatalf("status = %v, want Unavailable", status.Code(err))
	}
}

func newTestEnforcer(t *testing.T) *casbin.Enforcer {
	t.Helper()
	m, err := model.NewModelFromString(`
[request_definition]
r = sub, obj, act
[policy_definition]
p = sub, obj, act
[policy_effect]
e = some(where (p_eft == allow))
[matchers]
m = r.sub == p.sub && r.obj == p.obj && r.act == p.act
`)
	if err != nil {
		t.Fatal(err)
	}
	enforcer, err := casbin.NewEnforcer(m)
	if err != nil {
		t.Fatal(err)
	}
	return enforcer
}

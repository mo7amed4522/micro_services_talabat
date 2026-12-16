package authorization

import (
	"testing"

	"github.com/casbin/casbin/v2"
)

func TestResolveGRPCMutationActions(t *testing.T) {
	tests := []struct {
		method string
		action Action
	}{
		{"/talabat.product.v1.ProductService/CreateProduct", ActionCreate},
		{"/talabat.product.v1.ProductService/UpdateProduct", ActionUpdate},
		{"/talabat.product.v1.ProductService/DeleteProduct", ActionDelete},
		{"/talabat.product.v1.ProductService/GetProduct", ActionRead},
	}
	for _, test := range tests {
		permission, ok := ResolveGRPC(test.method)
		if !ok {
			t.Fatalf("ResolveGRPC(%q) returned no mapping", test.method)
		}
		if permission.Resource != "product" || permission.Action != test.action {
			t.Errorf("ResolveGRPC(%q) = %+v, want product/%s", test.method, permission, test.action)
		}
	}
}

func TestResolveGRPCRejectsUnmappedRPC(t *testing.T) {
	if _, ok := ResolveGRPC("/talabat.payment.v1.PaymentService/Refund"); ok {
		t.Fatal("expected unmapped RPC to fail closed")
	}
}

func TestMutationActionsAreExplicit(t *testing.T) {
	for _, action := range []Action{ActionCreate, ActionUpdate, ActionDelete} {
		if !IsMutation(action) {
			t.Errorf("%q must be a mutation", action)
		}
	}
	if IsMutation(ActionRead) {
		t.Fatal("read must not be classified as a mutation")
	}
}

func TestDefaultCasbinModelSupportsRolePermissions(t *testing.T) {
	m, err := DefaultModel()
	if err != nil {
		t.Fatal(err)
	}
	enforcer, err := casbin.NewEnforcer(m)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := enforcer.AddPolicy("admin", "product", "create"); err != nil {
		t.Fatal(err)
	}
	if _, err := enforcer.AddGroupingPolicy("editor", "admin"); err != nil {
		t.Fatal(err)
	}
	allowed, err := enforcer.Enforce("editor", "product", "create")
	if err != nil {
		t.Fatal(err)
	}
	if !allowed {
		t.Fatal("role should inherit explicitly granted permission")
	}
	allowed, err = enforcer.Enforce("editor", "product", "delete")
	if err != nil {
		t.Fatal(err)
	}
	if allowed {
		t.Fatal("create permission must not grant delete")
	}
}

func TestResolveHTTPMutationActions(t *testing.T) {
	tests := []struct {
		method string
		action Action
	}{
		{"POST", ActionCreate},
		{"PUT", ActionUpdate},
		{"PATCH", ActionUpdate},
		{"DELETE", ActionDelete},
		{"GET", ActionRead},
	}
	for _, test := range tests {
		permission, ok := ResolveHTTP(test.method, "/api/v1/products/:id", "")
		if !ok {
			t.Fatalf("ResolveHTTP(%q) returned no mapping", test.method)
		}
		if permission.Resource != "product" || permission.Action != test.action {
			t.Errorf("ResolveHTTP(%q) = %+v, want product/%s", test.method, permission, test.action)
		}
	}
}

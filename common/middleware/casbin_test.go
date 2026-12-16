package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	commonjwt "talabat/common/jwt"

	"github.com/casbin/casbin/v2"
	"github.com/casbin/casbin/v2/model"
	"github.com/gin-gonic/gin"
	jwtlib "github.com/golang-jwt/jwt/v5"
)

func TestCasbinMiddlewareRequiresSeparateMutationPermission(t *testing.T) {
	gin.SetMode(gin.TestMode)
	enforcer := newTestEnforcer(t)
	if _, err := enforcer.AddPolicy("admin", "product", "create"); err != nil {
		t.Fatal(err)
	}
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("claims", &commonjwt.Claims{
			RegisteredClaims: jwtlib.RegisteredClaims{Subject: "user-1"},
			Role:             "admin",
		})
		c.Next()
	})
	router.DELETE("/api/v1/products/:id", Casbin(enforcer), func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodDelete, "/api/v1/products/1", nil))
	if response.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusForbidden)
	}
}

func TestCasbinMiddlewareFailsClosedWhenUnconfigured(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/api/v1/products", Casbin(nil), func(c *gin.Context) {
		c.Status(http.StatusCreated)
	})
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/v1/products", nil))
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusServiceUnavailable)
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

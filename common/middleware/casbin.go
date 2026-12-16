package middleware

import (
	"net/http"

	"talabat/common/authorization"
	commonjwt "talabat/common/jwt"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
)

func Casbin(enforcer *casbin.Enforcer, resourceOverride ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if enforcer == nil {
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"error": "authorization is not configured"})
			return
		}
		value, exists := c.Get("claims")
		claims, ok := value.(*commonjwt.Claims)
		if !exists || !ok || claims.Role == "" || claims.RegisteredClaims.Subject == "" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}
		override := ""
		if len(resourceOverride) > 0 {
			override = resourceOverride[0]
		}
		permission, ok := authorization.ResolveHTTP(c.Request.Method, c.FullPath(), override)
		if !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "route has no configured permission mapping"})
			return
		}
		allowed, err := enforcer.Enforce(claims.Role, permission.Resource, string(permission.Action))
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "authorization policy evaluation failed"})
			return
		}
		if !allowed {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}
		c.Next()
	}
}

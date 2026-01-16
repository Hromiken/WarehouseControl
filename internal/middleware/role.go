package middleware

import (
	"net/http"

	"WarehouseControl/internal/auth"

	"github.com/wb-go/wbf/ginext"
)

func RequireRole(roles ...string) ginext.HandlerFunc {
	allowed := make(map[string]struct{}, len(roles))
	for _, r := range roles {
		allowed[r] = struct{}{}
	}

	return func(c *ginext.Context) {
		role := auth.RoleFromContext(c.Request.Context())
		if role == "" {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		if _, ok := allowed[role]; !ok {
			c.AbortWithStatus(http.StatusForbidden)
			return
		}

		c.Next()
	}
}

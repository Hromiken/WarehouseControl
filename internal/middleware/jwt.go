package middleware

import (
	"net/http"
	"strings"

	"WarehouseControl/internal/auth"

	"github.com/golang-jwt/jwt/v5"
	"github.com/wb-go/wbf/ginext"
)

type JWTMiddleware struct {
	secret string
}

func NewJWT(secret string) *JWTMiddleware {
	return &JWTMiddleware{secret: secret}
}

func (m *JWTMiddleware) RequireAuth() ginext.HandlerFunc {
	return func(c *ginext.Context) {
		h := c.GetHeader("Authorization")
		if h == "" {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		parts := strings.SplitN(h, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		tokenStr := parts[1]

		token, err := jwt.ParseWithClaims(
			tokenStr,
			&auth.Claims{},
			func(t *jwt.Token) (interface{}, error) {
				return []byte(m.secret), nil
			},
		)

		if err != nil || !token.Valid {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		claims := token.Claims.(*auth.Claims)

		ctx := auth.ContextWithUser(
			c.Request.Context(),
			claims.UserID,
			claims.Role,
		)

		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}

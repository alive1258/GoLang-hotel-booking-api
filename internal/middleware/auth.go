package middleware

import (
	"strings"

	"hotel-booking-api/internal/utils"

	"github.com/labstack/echo/v4"
)

func JWTAuth(secret string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			auth := c.Request().Header.Get("Authorization")
			if auth == "" {
				return utils.Unauthorized(c, "missing authorization header")
			}
			parts := strings.SplitN(auth, " ", 2)
			if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
				return utils.Unauthorized(c, "invalid authorization format")
			}

			claims, err := utils.ParseToken(secret, parts[1])
			if err != nil {
				return utils.Unauthorized(c, "invalid or expired token")
			}

			c.Set("user_id", claims.UserID)
			c.Set("user_email", claims.Email)
			c.Set("user_role", claims.Role)
			return next(c)
		}
	}
}
package middleware

import (
	"hotel-booking-api/internal/utils"

	"github.com/labstack/echo/v4"
)

func AdminOnly() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			role, _ := c.Get("user_role").(string)
			if role != "admin" {
				return utils.Forbidden(c, "admin access required")
			}
			return next(c)
		}
	}
}
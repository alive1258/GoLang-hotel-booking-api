package utils

import "github.com/labstack/echo/v4"

type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

func OK(c echo.Context, data interface{}) error {
	return c.JSON(200, APIResponse{Success: true, Data: data})
}

func Created(c echo.Context, data interface{}) error {
	return c.JSON(201, APIResponse{Success: true, Data: data})
}

func BadRequest(c echo.Context, msg string) error {
	return c.JSON(400, APIResponse{Success: false, Error: msg})
}

func Unauthorized(c echo.Context, msg string) error {
	return c.JSON(401, APIResponse{Success: false, Error: msg})
}

func Forbidden(c echo.Context, msg string) error {
	return c.JSON(403, APIResponse{Success: false, Error: msg})
}

func NotFound(c echo.Context, msg string) error {
	return c.JSON(404, APIResponse{Success: false, Error: msg})
}

func Conflict(c echo.Context, msg string) error {
	return c.JSON(409, APIResponse{Success: false, Error: msg})
}

func ServerError(c echo.Context, msg string) error {
	return c.JSON(500, APIResponse{Success: false, Error: msg})
}
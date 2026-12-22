package handler

import (
	"errors"

	"hotel-booking-api/internal/dto"
	"hotel-booking-api/internal/service"
	"hotel-booking-api/internal/utils"

	"github.com/labstack/echo/v4"
)

type AuthHandler struct {
	svc *service.AuthService
}

func NewAuthHandler(svc *service.AuthService) *AuthHandler {
	return &AuthHandler{svc: svc}
}

func (h *AuthHandler) Register(c echo.Context) error {
	var req dto.RegisterRequest
	if err := c.Bind(&req); err != nil {
		return utils.BadRequest(c, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return utils.BadRequest(c, err.Error())
	}

	res, err := h.svc.Register(req)
	if err != nil {
		if errors.Is(err, service.ErrEmailTaken) {
			return utils.Conflict(c, err.Error())
		}
		return utils.ServerError(c, "failed to register user")
	}
	return utils.Created(c, res)
}

func (h *AuthHandler) Login(c echo.Context) error {
	var req dto.LoginRequest
	if err := c.Bind(&req); err != nil {
		return utils.BadRequest(c, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return utils.BadRequest(c, err.Error())
	}

	res, err := h.svc.Login(req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCreds) {
			return utils.Unauthorized(c, err.Error())
		}
		return utils.ServerError(c, "login failed")
	}
	return utils.OK(c, res)
}

func (h *AuthHandler) Me(c echo.Context) error {
	userID := c.Get("user_id").(string)
	user, err := h.svc.GetByID(userID)
	if err != nil || user == nil {
		return utils.NotFound(c, "user not found")
	}
	return utils.OK(c, user)
}
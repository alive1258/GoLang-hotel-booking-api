package handler

import (
	"errors"
	"strconv"

	"hotel-booking-api/internal/dto"
	"hotel-booking-api/internal/service"
	"hotel-booking-api/internal/utils"

	"github.com/labstack/echo/v4"
)

type BookingHandler struct {
	svc *service.BookingService
}

func NewBookingHandler(svc *service.BookingService) *BookingHandler {
	return &BookingHandler{svc: svc}
}

func (h *BookingHandler) Create(c echo.Context) error {
	var req dto.BookingRequest
	if err := c.Bind(&req); err != nil {
		return utils.BadRequest(c, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return utils.BadRequest(c, err.Error())
	}
	userID := c.Get("user_id").(string)
	booking, err := h.svc.Create(userID, req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrRoomNotFound):
			return utils.NotFound(c, err.Error())
		case errors.Is(err, service.ErrRoomUnavailable):
			return utils.Conflict(c, err.Error())
		default:
			return utils.BadRequest(c, err.Error())
		}
	}
	return utils.Created(c, booking)
}

func (h *BookingHandler) ListMine(c echo.Context) error {
	userID := c.Get("user_id").(string)
	list, err := h.svc.ListMine(userID)
	if err != nil {
		return utils.ServerError(c, "failed to fetch bookings")
	}
	return utils.OK(c, list)
}

func (h *BookingHandler) Get(c echo.Context) error {
	userID := c.Get("user_id").(string)
	role := c.Get("user_role").(string)
	b, err := h.svc.Get(userID, role, c.Param("id"))
	if err != nil {
		if errors.Is(err, service.ErrBookingNotFound) {
			return utils.NotFound(c, err.Error())
		}
		if errors.Is(err, service.ErrNotOwner) {
			return utils.Forbidden(c, err.Error())
		}
		return utils.ServerError(c, "failed to fetch booking")
	}
	return utils.OK(c, b)
}

func (h *BookingHandler) Cancel(c echo.Context) error {
	userID := c.Get("user_id").(string)
	role := c.Get("user_role").(string)
	b, err := h.svc.Cancel(userID, role, c.Param("id"))
	if err != nil {
		switch {
		case errors.Is(err, service.ErrBookingNotFound):
			return utils.NotFound(c, err.Error())
		case errors.Is(err, service.ErrNotOwner):
			return utils.Forbidden(c, err.Error())
		case errors.Is(err, service.ErrCannotCancel):
			return utils.Conflict(c, err.Error())
		default:
			return utils.ServerError(c, "failed to cancel booking")
		}
	}
	return utils.OK(c, b)
}

func (h *BookingHandler) ListAll(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	list, total, err := h.svc.ListAll(page, limit)
	if err != nil {
		return utils.ServerError(c, "failed to fetch bookings")
	}
	return utils.OK(c, map[string]interface{}{
		"items": list,
		"total": total,
		"page":  max(page, 1),
		"limit": max(limit, 20),
	})
}

func (h *BookingHandler) UpdateStatus(c echo.Context) error {
	var req dto.BookingStatusRequest
	if err := c.Bind(&req); err != nil {
		return utils.BadRequest(c, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return utils.BadRequest(c, err.Error())
	}
	b, err := h.svc.UpdateStatus(c.Param("id"), req.Status)
	if err != nil {
		if errors.Is(err, service.ErrBookingNotFound) {
			return utils.NotFound(c, err.Error())
		}
		return utils.ServerError(c, "failed to update status")
	}
	return utils.OK(c, b)
}
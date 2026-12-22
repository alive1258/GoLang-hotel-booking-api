package handler

import (
	"errors"

	"hotel-booking-api/internal/dto"
	"hotel-booking-api/internal/service"
	"hotel-booking-api/internal/utils"

	"github.com/labstack/echo/v4"
)

type HotelHandler struct {
	svc *service.HotelService
}

func NewHotelHandler(svc *service.HotelService) *HotelHandler {
	return &HotelHandler{svc: svc}
}

func (h *HotelHandler) List(c echo.Context) error {
	var q dto.HotelQuery
	if err := c.Bind(&q); err != nil {
		return utils.BadRequest(c, "invalid query")
	}
	hotels, total, err := h.svc.List(q)
	if err != nil {
		return utils.ServerError(c, "failed to fetch hotels")
	}
	return utils.OK(c, map[string]interface{}{
		"items": hotels,
		"total": total,
		"page":  max(q.Page, 1),
		"limit": max(q.Limit, 20),
	})
}

func (h *HotelHandler) Get(c echo.Context) error {
	hotel, err := h.svc.Get(c.Param("id"))
	if err != nil {
		if errors.Is(err, service.ErrHotelNotFound) {
			return utils.NotFound(c, err.Error())
		}
		return utils.ServerError(c, "failed to fetch hotel")
	}
	return utils.OK(c, hotel)
}

func (h *HotelHandler) Create(c echo.Context) error {
	var req dto.HotelRequest
	if err := c.Bind(&req); err != nil {
		return utils.BadRequest(c, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return utils.BadRequest(c, err.Error())
	}
	hotel, err := h.svc.Create(req)
	if err != nil {
		return utils.ServerError(c, "failed to create hotel")
	}
	return utils.Created(c, hotel)
}

func (h *HotelHandler) Update(c echo.Context) error {
	var req dto.HotelRequest
	if err := c.Bind(&req); err != nil {
		return utils.BadRequest(c, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return utils.BadRequest(c, err.Error())
	}
	hotel, err := h.svc.Update(c.Param("id"), req)
	if err != nil {
		if errors.Is(err, service.ErrHotelNotFound) {
			return utils.NotFound(c, err.Error())
		}
		return utils.ServerError(c, "failed to update hotel")
	}
	return utils.OK(c, hotel)
}

func (h *HotelHandler) Delete(c echo.Context) error {
	if err := h.svc.Delete(c.Param("id")); err != nil {
		if errors.Is(err, service.ErrHotelNotFound) {
			return utils.NotFound(c, err.Error())
		}
		return utils.ServerError(c, "failed to delete hotel")
	}
	return utils.OK(c, map[string]string{"message": "hotel deleted"})
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
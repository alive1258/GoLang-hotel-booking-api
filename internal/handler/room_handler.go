package handler

import (
	"errors"

	"hotel-booking-api/internal/dto"
	"hotel-booking-api/internal/service"
	"hotel-booking-api/internal/utils"

	"github.com/labstack/echo/v4"
)

type RoomHandler struct {
	svc *service.RoomService
}

func NewRoomHandler(svc *service.RoomService) *RoomHandler {
	return &RoomHandler{svc: svc}
}

func (h *RoomHandler) ListByHotel(c echo.Context) error {
	rooms, err := h.svc.ListByHotel(c.Param("id"))
	if err != nil {
		return utils.ServerError(c, "failed to fetch rooms")
	}
	return utils.OK(c, rooms)
}

func (h *RoomHandler) Get(c echo.Context) error {
	room, err := h.svc.Get(c.Param("id"))
	if err != nil {
		if errors.Is(err, service.ErrRoomNotFound) {
			return utils.NotFound(c, err.Error())
		}
		return utils.ServerError(c, "failed to fetch room")
	}
	return utils.OK(c, room)
}

func (h *RoomHandler) Search(c echo.Context) error {
	var q dto.RoomSearchQuery
	if err := c.Bind(&q); err != nil {
		return utils.BadRequest(c, "invalid query")
	}
	if err := c.Validate(&q); err != nil {
		return utils.BadRequest(c, err.Error())
	}
	rooms, err := h.svc.Search(q)
	if err != nil {
		return utils.BadRequest(c, err.Error())
	}
	return utils.OK(c, rooms)
}

func (h *RoomHandler) Create(c echo.Context) error {
	var req dto.RoomRequest
	if err := c.Bind(&req); err != nil {
		return utils.BadRequest(c, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return utils.BadRequest(c, err.Error())
	}
	room, err := h.svc.Create(c.Param("id"), req)
	if err != nil {
		if errors.Is(err, service.ErrHotelNotFound) {
			return utils.NotFound(c, err.Error())
		}
		return utils.ServerError(c, "failed to create room")
	}
	return utils.Created(c, room)
}

func (h *RoomHandler) Update(c echo.Context) error {
	var req dto.RoomRequest
	if err := c.Bind(&req); err != nil {
		return utils.BadRequest(c, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return utils.BadRequest(c, err.Error())
	}
	room, err := h.svc.Update(c.Param("id"), req)
	if err != nil {
		if errors.Is(err, service.ErrRoomNotFound) {
			return utils.NotFound(c, err.Error())
		}
		return utils.ServerError(c, "failed to update room")
	}
	return utils.OK(c, room)
}

func (h *RoomHandler) Delete(c echo.Context) error {
	if err := h.svc.Delete(c.Param("id")); err != nil {
		if errors.Is(err, service.ErrRoomNotFound) {
			return utils.NotFound(c, err.Error())
		}
		return utils.ServerError(c, "failed to delete room")
	}
	return utils.OK(c, map[string]string{"message": "room deleted"})
}
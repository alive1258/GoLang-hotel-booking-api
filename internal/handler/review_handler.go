package handler

import (
	"errors"

	"hotel-booking-api/internal/dto"
	"hotel-booking-api/internal/service"
	"hotel-booking-api/internal/utils"

	"github.com/labstack/echo/v4"
)

type ReviewHandler struct {
	svc *service.ReviewService
}

func NewReviewHandler(svc *service.ReviewService) *ReviewHandler {
	return &ReviewHandler{svc: svc}
}

func (h *ReviewHandler) Create(c echo.Context) error {
	var req dto.ReviewRequest
	if err := c.Bind(&req); err != nil {
		return utils.BadRequest(c, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return utils.BadRequest(c, err.Error())
	}
	userID := c.Get("user_id").(string)
	rev, err := h.svc.Create(userID, req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrBookingNotFound):
			return utils.NotFound(c, err.Error())
		case errors.Is(err, service.ErrNotOwner):
			return utils.Forbidden(c, err.Error())
		case errors.Is(err, service.ErrBookingNotCompleted), errors.Is(err, service.ErrAlreadyReviewed):
			return utils.Conflict(c, err.Error())
		default:
			return utils.ServerError(c, "failed to create review")
		}
	}
	return utils.Created(c, rev)
}

func (h *ReviewHandler) ListByHotel(c echo.Context) error {
	list, err := h.svc.ListByHotel(c.Param("id"))
	if err != nil {
		return utils.ServerError(c, "failed to fetch reviews")
	}
	return utils.OK(c, list)
}
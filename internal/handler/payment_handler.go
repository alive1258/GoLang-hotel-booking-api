package handler

import (
	"errors"

	"hotel-booking-api/internal/dto"
	"hotel-booking-api/internal/service"
	"hotel-booking-api/internal/utils"

	"github.com/labstack/echo/v4"
)

type PaymentHandler struct {
	svc *service.PaymentService
}

func NewPaymentHandler(svc *service.PaymentService) *PaymentHandler {
	return &PaymentHandler{svc: svc}
}

func (h *PaymentHandler) Pay(c echo.Context) error {
	var req dto.PayRequest
	if err := c.Bind(&req); err != nil {
		return utils.BadRequest(c, "invalid request body")
	}
	if err := c.Validate(&req); err != nil {
		return utils.BadRequest(c, err.Error())
	}
	payment, err := h.svc.Pay(c.Param("bookingId"), req.Method)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrBookingNotFound):
			return utils.NotFound(c, err.Error())
		case errors.Is(err, service.ErrAlreadyPaid), errors.Is(err, service.ErrBookingNotPending):
			return utils.Conflict(c, err.Error())
		default:
			return utils.ServerError(c, "payment failed")
		}
	}
	return utils.OK(c, payment)
}

func (h *PaymentHandler) GetByBooking(c echo.Context) error {
	p, err := h.svc.GetByBooking(c.Param("bookingId"))
	if err != nil {
		if errors.Is(err, service.ErrPaymentNotFound) {
			return utils.NotFound(c, err.Error())
		}
		return utils.ServerError(c, "failed to fetch payment")
	}
	return utils.OK(c, p)
}
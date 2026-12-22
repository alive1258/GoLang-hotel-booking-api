package handler

import (
	"hotel-booking-api/internal/repository"
	"hotel-booking-api/internal/service"
	"hotel-booking-api/internal/utils"

	"github.com/labstack/echo/v4"
)

type AdminHandler struct {
	hotels   *service.HotelService
	rooms    *service.RoomService
	bookings *service.BookingService
	users    *repository.UserRepository
}

func NewAdminHandler(
	hotels *service.HotelService,
	rooms *service.RoomService,
	bookings *service.BookingService,
	users *repository.UserRepository,
) *AdminHandler {
	return &AdminHandler{
		hotels:   hotels,
		rooms:    rooms,
		bookings: bookings,
		users:    users,
	}
}

func (h *AdminHandler) Stats(c echo.Context) error {
	userCount, _ := h.users.Count()
	bookingCount, _ := h.bookings.ListAll(1, 1) // reuse to get total
	_, totalBookings, _ := h.bookings.ListAll(1, 1)
	_ = bookingCount

	return utils.OK(c, map[string]interface{}{
		"total_users":    userCount,
		"total_bookings": totalBookings,
	})
}
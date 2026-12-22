package service

import (
	"errors"
	"time"

	"hotel-booking-api/internal/dto"
	"hotel-booking-api/internal/models"
	"hotel-booking-api/internal/repository"
)

type BookingService struct {
	bookings *repository.BookingRepository
	rooms    *repository.RoomRepository
	hotels   *repository.HotelRepository
	payments *repository.PaymentRepository
}

func NewBookingService(
	bookings *repository.BookingRepository,
	rooms *repository.RoomRepository,
	hotels *repository.HotelRepository,
	payments *repository.PaymentRepository,
) *BookingService {
	return &BookingService{
		bookings: bookings,
		rooms:    rooms,
		hotels:   hotels,
		payments: payments,
	}
}

var (
	ErrBookingNotFound = errors.New("booking not found")
	ErrRoomUnavailable = errors.New("room is not available for the selected dates")
	ErrNotOwner        = errors.New("you do not own this booking")
	ErrCannotCancel    = errors.New("booking cannot be cancelled")
)

func (s *BookingService) Create(userID string, req dto.BookingRequest) (*models.Booking, error) {
	room, err := s.rooms.FindByID(req.RoomID)
	if err != nil {
		return nil, err
	}
	if room == nil {
		return nil, ErrRoomNotFound
	}

	checkIn, err := time.Parse("2006-01-02", req.CheckIn)
	if err != nil {
		return nil, errors.New("invalid check_in format (YYYY-MM-DD)")
	}
	checkOut, err := time.Parse("2006-01-02", req.CheckOut)
	if err != nil {
		return nil, errors.New("invalid check_out format (YYYY-MM-DD)")
	}
	if !checkOut.After(checkIn) {
		return nil, ErrInvalidDates
	}
	if req.Guests > room.Capacity {
		return nil, errors.New("guests exceed room capacity")
	}

	conflict, err := s.bookings.HasConflict(room.ID, checkIn, checkOut)
	if err != nil {
		return nil, err
	}
	if conflict {
		return nil, ErrRoomUnavailable
	}

	nights := int(checkOut.Sub(checkIn).Hours() / 24)
	total := room.PricePerNight * float64(nights)

	booking := &models.Booking{
		UserID:     userID,
		HotelID:    room.HotelID,
		RoomID:     room.ID,
		CheckIn:    checkIn,
		CheckOut:   checkOut,
		Guests:     req.Guests,
		TotalPrice: total,
		Status:     models.BookingPending,
		Notes:      req.Notes,
	}
	if err := s.bookings.Create(booking); err != nil {
		return nil, err
	}

	// Automatically create a pending payment record
	payment := &models.Payment{
		BookingID: booking.ID,
		Amount:    total,
		Currency:  "USD",
		Status:    models.PaymentPending,
	}
	_ = s.payments.Create(payment)

	return s.bookings.FindByID(booking.ID)
}

func (s *BookingService) Get(userID, role, bookingID string) (*models.Booking, error) {
	b, err := s.bookings.FindByID(bookingID)
	if err != nil {
		return nil, err
	}
	if b == nil {
		return nil, ErrBookingNotFound
	}
	if role != string(models.RoleAdmin) && b.UserID != userID {
		return nil, ErrNotOwner
	}
	return b, nil
}

func (s *BookingService) ListMine(userID string) ([]models.Booking, error) {
	return s.bookings.ListByUser(userID)
}

func (s *BookingService) ListAll(page, limit int) ([]models.Booking, int64, error) {
	return s.bookings.ListAll(page, limit)
}

func (s *BookingService) Cancel(userID, role, bookingID string) (*models.Booking, error) {
	b, err := s.Get(userID, role, bookingID)
	if err != nil {
		return nil, err
	}
	if b.Status == models.BookingCancelled || b.Status == models.BookingCompleted {
		return nil, ErrCannotCancel
	}
	b.Status = models.BookingCancelled
	if err := s.bookings.Update(b); err != nil {
		return nil, err
	}
	return b, nil
}

func (s *BookingService) UpdateStatus(bookingID, status string) (*models.Booking, error) {
	b, err := s.bookings.FindByID(bookingID)
	if err != nil {
		return nil, err
	}
	if b == nil {
		return nil, ErrBookingNotFound
	}
	b.Status = models.BookingStatus(status)
	if err := s.bookings.Update(b); err != nil {
		return nil, err
	}
	return b, nil
}
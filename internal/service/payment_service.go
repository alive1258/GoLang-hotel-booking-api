package service

import (
	"errors"
	"time"

	"hotel-booking-api/internal/models"
	"hotel-booking-api/internal/repository"

	"github.com/google/uuid"
)

type PaymentService struct {
	payments *repository.PaymentRepository
	bookings *repository.BookingRepository
}

func NewPaymentService(payments *repository.PaymentRepository, bookings *repository.BookingRepository) *PaymentService {
	return &PaymentService{payments: payments, bookings: bookings}
}

var (
	ErrPaymentNotFound = errors.New("payment not found")
	ErrAlreadyPaid     = errors.New("booking already paid")
	ErrBookingNotPending = errors.New("booking is not pending payment")
)

// Pay simulates a successful payment. In production you'd integrate with
// Stripe / PayPal / SSLCommerz here.
func (s *PaymentService) Pay(bookingID, method string) (*models.Payment, error) {
	booking, err := s.bookings.FindByID(bookingID)
	if err != nil {
		return nil, err
	}
	if booking == nil {
		return nil, ErrBookingNotFound
	}
	if booking.Status != models.BookingPending {
		return nil, ErrBookingNotPending
	}

	payment, err := s.payments.FindByBookingID(bookingID)
	if err != nil {
		return nil, err
	}
	if payment == nil {
		payment = &models.Payment{
			BookingID: bookingID,
			Amount:    booking.TotalPrice,
			Currency:  "USD",
			Status:    models.PaymentPending,
		}
		if err := s.payments.Create(payment); err != nil {
			return nil, err
		}
	}
	if payment.Status == models.PaymentPaid {
		return nil, ErrAlreadyPaid
	}

	now := time.Now()
	payment.Status = models.PaymentPaid
	payment.Method = method
	payment.TransactionID = "TXN-" + uuid.NewString()[:8]
	payment.PaidAt = &now
	if err := s.payments.Update(payment); err != nil {
		return nil, err
	}

	// Confirm booking
	booking.Status = models.BookingConfirmed
	if err := s.bookings.Update(booking); err != nil {
		return nil, err
	}

	return payment, nil
}

func (s *PaymentService) GetByBooking(bookingID string) (*models.Payment, error) {
	p, err := s.payments.FindByBookingID(bookingID)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, ErrPaymentNotFound
	}
	return p, nil
}
package service

import (
	"errors"

	"hotel-booking-api/internal/dto"
	"hotel-booking-api/internal/models"
	"hotel-booking-api/internal/repository"
)

type ReviewService struct {
	reviews  *repository.ReviewRepository
	bookings *repository.BookingRepository
	hotels   *repository.HotelRepository
}

func NewReviewService(
	reviews *repository.ReviewRepository,
	bookings *repository.BookingRepository,
	hotels *repository.HotelRepository,
) *ReviewService {
	return &ReviewService{reviews: reviews, bookings: bookings, hotels: hotels}
}

var (
	ErrBookingNotCompleted = errors.New("you can only review completed stays")
	ErrAlreadyReviewed     = errors.New("booking already reviewed")
)

func (s *ReviewService) Create(userID string, req dto.ReviewRequest) (*models.Review, error) {
	booking, err := s.bookings.FindByID(req.BookingID)
	if err != nil {
		return nil, err
	}
	if booking == nil {
		return nil, ErrBookingNotFound
	}
	if booking.UserID != userID {
		return nil, ErrNotOwner
	}
	if booking.Status != models.BookingCompleted && booking.Status != models.BookingConfirmed {
		return nil, ErrBookingNotCompleted
	}

	existing, err := s.reviews.FindByBookingID(req.BookingID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, ErrAlreadyReviewed
	}

	rev := &models.Review{
		UserID:    userID,
		HotelID:   booking.HotelID,
		BookingID: booking.ID,
		Rating:    req.Rating,
		Comment:   req.Comment,
	}
	if err := s.reviews.Create(rev); err != nil {
		return nil, err
	}

	// Recalculate hotel rating
	_ = s.hotels.UpdateRating(booking.HotelID)

	return rev, nil
}

func (s *ReviewService) ListByHotel(hotelID string) ([]models.Review, error) {
	return s.reviews.ListByHotel(hotelID)
}
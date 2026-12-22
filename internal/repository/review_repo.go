package repository

import (
	"errors"

	"hotel-booking-api/internal/models"

	"gorm.io/gorm"
)

type ReviewRepository struct {
	db *gorm.DB
}

func NewReviewRepository(db *gorm.DB) *ReviewRepository {
	return &ReviewRepository{db: db}
}

func (r *ReviewRepository) Create(rev *models.Review) error {
	return r.db.Create(rev).Error
}

func (r *ReviewRepository) FindByBookingID(bookingID string) (*models.Review, error) {
	var rev models.Review
	err := r.db.Where("booking_id = ?", bookingID).First(&rev).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &rev, err
}

func (r *ReviewRepository) ListByHotel(hotelID string) ([]models.Review, error) {
	var list []models.Review
	err := r.db.Preload("User").
		Where("hotel_id = ?", hotelID).
		Order("created_at DESC").
		Find(&list).Error
	return list, err
}
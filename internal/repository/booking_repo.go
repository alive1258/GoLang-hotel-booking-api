package repository

import (
	"errors"
	"time"

	"hotel-booking-api/internal/models"

	"gorm.io/gorm"
)

type BookingRepository struct {
	db *gorm.DB
}

func NewBookingRepository(db *gorm.DB) *BookingRepository {
	return &BookingRepository{db: db}
}

func (r *BookingRepository) Create(b *models.Booking) error {
	return r.db.Create(b).Error
}

func (r *BookingRepository) Update(b *models.Booking) error {
	return r.db.Save(b).Error
}

func (r *BookingRepository) FindByID(id string) (*models.Booking, error) {
	var b models.Booking
	err := r.db.Preload("User").Preload("Hotel").Preload("Room").
		First(&b, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &b, err
}

func (r *BookingRepository) ListByUser(userID string) ([]models.Booking, error) {
	var list []models.Booking
	err := r.db.Preload("Hotel").Preload("Room").
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&list).Error
	return list, err
}

func (r *BookingRepository) ListAll(page, limit int) ([]models.Booking, int64, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}
	var total int64
	if err := r.db.Model(&models.Booking{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []models.Booking
	err := r.db.Preload("User").Preload("Hotel").Preload("Room").
		Order("created_at DESC").
		Offset((page - 1) * limit).Limit(limit).
		Find(&list).Error
	return list, total, err
}

// HasConflict returns true if a room already has a booking overlapping
// the given range (ignoring cancelled/completed bookings).
func (r *BookingRepository) HasConflict(roomID string, checkIn, checkOut time.Time) (bool, error) {
	var count int64
	err := r.db.Model(&models.Booking{}).
		Where("room_id = ?", roomID).
		Where("status IN ?", []models.BookingStatus{models.BookingPending, models.BookingConfirmed}).
		Where("check_in < ? AND check_out > ?", checkOut, checkIn).
		Count(&count).Error
	return count > 0, err
}

func (r *BookingRepository) Count() (int64, error) {
	var n int64
	err := r.db.Model(&models.Booking{}).Count(&n).Error
	return n, err
}

func (r *BookingRepository) Revenue() (float64, error) {
	var sum float64
	err := r.db.Model(&models.Booking{}).
		Where("status IN ?", []models.BookingStatus{models.BookingConfirmed, models.BookingCompleted}).
		Select("COALESCE(SUM(total_price), 0)").
		Scan(&sum).Error
	return sum, err
}
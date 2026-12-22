package repository

import (
	"errors"

	"hotel-booking-api/internal/models"

	"gorm.io/gorm"
)

type HotelRepository struct {
	db *gorm.DB
}

func NewHotelRepository(db *gorm.DB) *HotelRepository {
	return &HotelRepository{db: db}
}

type HotelFilter struct {
	City     string
	Country  string
	MinPrice *float64
	MaxPrice *float64
	Rating   *float64
	Page     int
	Limit    int
}

func (r *HotelRepository) Create(h *models.Hotel) error {
	return r.db.Create(h).Error
}

func (r *HotelRepository) Update(h *models.Hotel) error {
	return r.db.Save(h).Error
}

func (r *HotelRepository) Delete(id string) error {
	return r.db.Delete(&models.Hotel{}, "id = ?", id).Error
}

func (r *HotelRepository) FindByID(id string) (*models.Hotel, error) {
	var h models.Hotel
	err := r.db.Preload("Rooms").First(&h, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &h, err
}

func (r *HotelRepository) List(f HotelFilter) ([]models.Hotel, int64, error) {
	q := r.db.Model(&models.Hotel{})

	if f.City != "" {
		q = q.Where("LOWER(city) LIKE LOWER(?)", "%"+f.City+"%")
	}
	if f.Country != "" {
		q = q.Where("LOWER(country) LIKE LOWER(?)", "%"+f.Country+"%")
	}
	if f.Rating != nil {
		q = q.Where("rating >= ?", *f.Rating)
	}
	if f.MinPrice != nil || f.MaxPrice != nil {
		q = q.Where(`id IN (
			SELECT hotel_id FROM rooms
			WHERE (? IS NULL OR price_per_night >= ?)
			  AND (? IS NULL OR price_per_night <= ?)
		)`, f.MinPrice, f.MinPrice, f.MaxPrice, f.MaxPrice)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if f.Limit <= 0 {
		f.Limit = 20
	}
	if f.Page <= 0 {
		f.Page = 1
	}

	var hotels []models.Hotel
	err := q.Preload("Rooms").
		Order("rating DESC, name ASC").
		Offset((f.Page - 1) * f.Limit).
		Limit(f.Limit).
		Find(&hotels).Error
	return hotels, total, err
}

func (r *HotelRepository) UpdateRating(hotelID string) error {
	var avg float64
	if err := r.db.Model(&models.Review{}).
		Where("hotel_id = ?", hotelID).
		Select("COALESCE(AVG(rating), 0)").
		Scan(&avg).Error; err != nil {
		return err
	}
	return r.db.Model(&models.Hotel{}).
		Where("id = ?", hotelID).
		Update("rating", avg).Error
}
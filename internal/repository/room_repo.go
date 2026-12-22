package repository

import (
	"errors"
	"time"

	"hotel-booking-api/internal/models"

	"gorm.io/gorm"
)

type RoomRepository struct {
	db *gorm.DB
}

func NewRoomRepository(db *gorm.DB) *RoomRepository {
	return &RoomRepository{db: db}
}

func (r *RoomRepository) Create(room *models.Room) error {
	return r.db.Create(room).Error
}

func (r *RoomRepository) Update(room *models.Room) error {
	return r.db.Save(room).Error
}

func (r *RoomRepository) Delete(id string) error {
	return r.db.Delete(&models.Room{}, "id = ?", id).Error
}

func (r *RoomRepository) FindByID(id string) (*models.Room, error) {
	var room models.Room
	err := r.db.Preload("Hotel").First(&room, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &room, err
}

func (r *RoomRepository) ListByHotel(hotelID string) ([]models.Room, error) {
	var rooms []models.Room
	err := r.db.Where("hotel_id = ?", hotelID).Find(&rooms).Error
	return rooms, err
}

// AvailableRooms finds rooms in a hotel that have no conflicting bookings
// for the given date range.
func (r *RoomRepository) AvailableRooms(hotelID string, checkIn, checkOut time.Time) ([]models.Room, error) {
	var rooms []models.Room
	q := r.db.Model(&models.Room{}).
		Where("hotel_id = ?", hotelID)

	// Exclude rooms whose total units are fully booked in the range
	q = q.Where(`(
		total_units - (
			SELECT COUNT(*) FROM bookings
			WHERE bookings.room_id = rooms.id
			  AND bookings.status IN ('pending', 'confirmed')
			  AND bookings.check_in < ?
			  AND bookings.check_out > ?
		)
	) > 0`, checkOut, checkIn)

	err := q.Find(&rooms).Error
	return rooms, err
}

func (r *RoomRepository) Count() (int64, error) {
	var n int64
	err := r.db.Model(&models.Room{}).Count(&n).Error
	return n, err
}
package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RoomType string

const (
	RoomSingle     RoomType = "single"
	RoomDouble     RoomType = "double"
	RoomSuite      RoomType = "suite"
	RoomDeluxe     RoomType = "deluxe"
	RoomFamily     RoomType = "family"
)

type Room struct {
	ID          string    `gorm:"primaryKey;type:text" json:"id"`
	HotelID     string    `gorm:"index;not null" json:"hotel_id"`
	Hotel       *Hotel    `gorm:"foreignKey:HotelID" json:"hotel,omitempty"`
	Name        string    `gorm:"not null" json:"name"`
	RoomType    RoomType  `gorm:"not null" json:"room_type"`
	Description string    `json:"description"`
	PricePerNight float64 `gorm:"not null" json:"price_per_night"`
	Capacity    int       `gorm:"default:2" json:"capacity"`
	TotalUnits  int       `gorm:"default:1" json:"total_units"`
	ImageURL    string    `json:"image_url"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (r *Room) BeforeCreate(tx *gorm.DB) error {
	if r.ID == "" {
		r.ID = uuid.NewString()
	}
	return nil
}
package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Hotel struct {
	ID          string    `gorm:"primaryKey;type:text" json:"id"`
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
	City        string    `gorm:"index;not null" json:"city"`
	Country     string    `gorm:"not null" json:"country"`
	Address     string    `json:"address"`
	Rating      float64   `gorm:"default:0" json:"rating"`
	StarRating  int       `gorm:"default:3" json:"star_rating"`
	Amenities   string    `json:"amenities"` // comma-separated
	ImageURL    string    `json:"image_url"`
	Rooms       []Room    `gorm:"foreignKey:HotelID;constraint:OnDelete:CASCADE" json:"rooms,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (h *Hotel) BeforeCreate(tx *gorm.DB) error {
	if h.ID == "" {
		h.ID = uuid.NewString()
	}
	return nil
}
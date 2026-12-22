package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type BookingStatus string

const (
	BookingPending   BookingStatus = "pending"
	BookingConfirmed BookingStatus = "confirmed"
	BookingCancelled BookingStatus = "cancelled"
	BookingCompleted BookingStatus = "completed"
)

type Booking struct {
	ID         string        `gorm:"primaryKey;type:text" json:"id"`
	UserID     string        `gorm:"index;not null" json:"user_id"`
	User       *User         `gorm:"foreignKey:UserID" json:"user,omitempty"`
	HotelID    string        `gorm:"index;not null" json:"hotel_id"`
	Hotel      *Hotel        `gorm:"foreignKey:HotelID" json:"hotel,omitempty"`
	RoomID     string        `gorm:"index;not null" json:"room_id"`
	Room       *Room         `gorm:"foreignKey:RoomID" json:"room,omitempty"`
	CheckIn    time.Time     `gorm:"not null" json:"check_in"`
	CheckOut   time.Time     `gorm:"not null" json:"check_out"`
	Guests     int           `gorm:"default:1" json:"guests"`
	TotalPrice float64       `gorm:"not null" json:"total_price"`
	Status     BookingStatus `gorm:"default:pending;not null" json:"status"`
	Notes      string        `json:"notes"`
	CreatedAt  time.Time     `json:"created_at"`
	UpdatedAt  time.Time     `json:"updated_at"`
}

func (b *Booking) BeforeCreate(tx *gorm.DB) error {
	if b.ID == "" {
		b.ID = uuid.NewString()
	}
	return nil
}

func (b *Booking) Nights() int {
	return int(b.CheckOut.Sub(b.CheckIn).Hours() / 24)
}
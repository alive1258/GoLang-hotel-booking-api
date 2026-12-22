package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PaymentStatus string

const (
	PaymentPending  PaymentStatus = "pending"
	PaymentPaid     PaymentStatus = "paid"
	PaymentFailed   PaymentStatus = "failed"
	PaymentRefunded PaymentStatus = "refunded"
)

type Payment struct {
	ID            string        `gorm:"primaryKey;type:text" json:"id"`
	BookingID     string        `gorm:"index;not null" json:"booking_id"`
	Booking       *Booking      `gorm:"foreignKey:BookingID" json:"booking,omitempty"`
	Amount        float64       `gorm:"not null" json:"amount"`
	Currency      string        `gorm:"default:USD" json:"currency"`
	Status        PaymentStatus `gorm:"default:pending;not null" json:"status"`
	Method        string        `json:"method"`
	TransactionID string        `json:"transaction_id"`
	PaidAt        *time.Time    `json:"paid_at"`
	CreatedAt     time.Time     `json:"created_at"`
	UpdatedAt     time.Time     `json:"updated_at"`
}

func (p *Payment) BeforeCreate(tx *gorm.DB) error {
	if p.ID == "" {
		p.ID = uuid.NewString()
	}
	return nil
}
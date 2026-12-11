package models

import (
	"time"
)

type Booking struct {
	BaseModel
	BookingReference string `gorm:"type:varchar(40);not null;uniqueIndex"`
	EventID          string `gorm:"type:varchar(32);not null"`
	UserID           string `gorm:"type:varchar(32);not null"`

	Status           BookingStatus `gorm:"type:varchar(25);not null;default:PENDING_PAYMENT"`
	TotalAmountCents int64         `gorm:"not null;check:total_amount_cents >= 0"`

	ExpiresAt time.Time `gorm:"not null;index:idx_bookings_pending_expiry,where:status = 'PENDING_PAYMENT'"`

	IdempotencyKey string `gorm:"type:varchar(100);not null;uniqueIndex:idx_user_idempotency,priority:2"`
	RequestHash    string `gorm:"type:varchar(64);not null"`

	Event    Event         `gorm:"foreignKey:EventID"`
	User     MockUser      `gorm:"foreignKey:UserID"`
	Seats    []BookingSeat `gorm:"foreignKey:BookingID"`
	Payments []Payment     `gorm:"foreignKey:BookingID"`
}

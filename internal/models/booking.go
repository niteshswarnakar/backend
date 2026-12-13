package models

import (
	"time"
)

type Booking struct {
	BaseModel
	BookingReference string `gorm:"type:varchar(40);not null;uniqueIndex"`
	EventID          string `gorm:"type:varchar(32);not null"`

	// Plain mock-user id from the X-User-ID header (no users table / no auth
	UserID string `gorm:"type:varchar(64);not null;uniqueIndex:idx_user_idempotency,priority:1"`

	Status            BookingStatus `gorm:"type:varchar(25);not null;default:PENDING_PAYMENT"`
	TotalAmountDollar int64         `gorm:"not null;check:total_amount_dollar >= 0"`

	ExpiresAt time.Time `gorm:"not null;index:idx_bookings_pending_expiry,where:status = 'PENDING_PAYMENT'"`

	IdempotencyKey string `gorm:"type:varchar(100);not null;uniqueIndex:idx_user_idempotency,priority:2"`
	RequestHash    string `gorm:"type:varchar(64);not null"`

	Event    Event         `gorm:"foreignKey:EventID"`
	Seats    []BookingSeat `gorm:"foreignKey:BookingID"`
	Payments []Payment     `gorm:"foreignKey:BookingID"`
}

package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type EventStatus string
type BookingStatus string
type SeatStatus string
type PaymentStatus string

const (
	Event_DRAFT     EventStatus = "DRAFT"
	Event_PUBLISHED EventStatus = "PUBLISHED"
	Event_CANCELLED EventStatus = "CANCELLED"
)

const (
	Booking_PENDING_PAYMENT BookingStatus = "PENDING_PAYMENT"
	Booking_CONFIRMED       BookingStatus = "CONFIRMED"
	Booking_FAILED          BookingStatus = "FAILED"
	Booking_EXPIRED         BookingStatus = "EXPIRED"
)

const (
	Seat_AVAILABLE   SeatStatus = "AVAILABLE"
	Seat_RESERVED    SeatStatus = "RESERVED"
	Seat_SOLD        SeatStatus = "SOLD"
	Seat_UNAVAILABLE SeatStatus = "UNAVAILABLE"
)

const (
	Payment_INITIATED PaymentStatus = "INITIATED"
	Payment_SUCCEEDED PaymentStatus = "SUCCEEDED"
	Payment_FAILED    PaymentStatus = "FAILED"
)

type BaseModel struct {
	ID        string    `gorm:"type:string;primaryKey"  json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (b *BaseModel) BeforeCreate(tx *gorm.DB) error {
	if b.ID == "" {
		b.ID = uuid.New().String()
	}
	return nil
}

func NewID() string {
	return uuid.New().String()
}

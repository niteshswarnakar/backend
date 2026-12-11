package models

import (
	"time"
)

type Event struct {
	BaseModel
	Name     string      `gorm:"type:varchar(200);not null"`
	Venue    string      `gorm:"type:varchar(200);not null"`
	StartsAt time.Time   `gorm:"not null"`
	Status   EventStatus `gorm:"type:varchar(20);not null;default:DRAFT"`

	TicketTiers []TicketTier `gorm:"foreignKey:EventID"`
	Seats       []EventSeat  `gorm:"foreignKey:EventID"`
	Bookings    []Booking    `gorm:"foreignKey:EventID"`
}

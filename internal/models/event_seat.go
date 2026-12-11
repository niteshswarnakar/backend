package models

type EventSeat struct {
	BaseModel
	EventID      string `gorm:"type:varchar(32);not null;uniqueIndex:idx_event_seat_label,priority:1"`
	TicketTierID string `gorm:"type:varchar(32);not null"`

	SeatLabel  string  `gorm:"type:varchar(20);not null;uniqueIndex:idx_event_seat_label,priority:2"`
	Section    *string `gorm:"type:varchar(80)"`
	RowLabel   *string `gorm:"type:varchar(10)"`
	SeatNumber *int

	Status           SeatStatus `gorm:"type:varchar(20);not null;default:AVAILABLE;index:idx_event_seats_event_status,priority:2"`
	CurrentBookingID *string    `gorm:"type:varchar(32);index"`

	Event          Event         `gorm:"foreignKey:EventID"`
	TicketTier     TicketTier    `gorm:"foreignKey:TicketTierID"`
	Booking        *Booking      `gorm:"foreignKey:CurrentBookingID"`
	BookingHistory []BookingSeat `gorm:"foreignKey:EventSeatID"`
}

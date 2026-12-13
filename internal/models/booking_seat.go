package models

type BookingSeat struct {
	BaseModel
	BookingID   string `gorm:"type:varchar(32);not null;uniqueIndex:idx_booking_event_seat,priority:1"`
	EventSeatID string `gorm:"type:varchar(32);not null;uniqueIndex:idx_booking_event_seat,priority:2"`

	SeatLabel       string `gorm:"type:varchar(20);not null"`
	TicketTierName  string `gorm:"type:varchar(80);not null"`
	UnitPriceDollar int64  `gorm:"not null;check:unit_price_dollar >= 0"`

	Booking   Booking   `gorm:"foreignKey:BookingID"`
	EventSeat EventSeat `gorm:"foreignKey:EventSeatID"`
}

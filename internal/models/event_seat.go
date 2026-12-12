package models

import "fmt"

type EventSeat struct {
	BaseModel
	EventID      string `gorm:"type:varchar(32);not null;uniqueIndex:idx_event_seat_label,priority:1"`
	TicketTierID string `gorm:"type:varchar(32);not null"`

	SeatLabel  string  `gorm:"type:varchar(20);not null;uniqueIndex:idx_event_seat_label,priority:2"`
	Section    *string `gorm:"type:varchar(80)"`
	RowLabel   *string `gorm:"type:varchar(10)"`
	SeatNumber int

	Status           SeatStatus `gorm:"type:varchar(20);not null;default:AVAILABLE;index:idx_event_seats_event_status,priority:2"`
	CurrentBookingID *string    `gorm:"type:varchar(32);index"`

	Event          Event         `gorm:"foreignKey:EventID"`
	TicketTier     TicketTier    `gorm:"foreignKey:TicketTierID"`
	Booking        *Booking      `gorm:"foreignKey:CurrentBookingID"`
	BookingHistory []BookingSeat `gorm:"foreignKey:EventSeatID"`
}

func GenerateEventSeats(eventID, tierID string, tier TicketTierName, count int) []EventSeat {
	prefix := TierSeatPrefixes[tier]
	seats := make([]EventSeat, 0, count)
	for i := 1; i <= count; i++ {
		seats = append(seats, EventSeat{
			EventID:      eventID,
			TicketTierID: tierID,
			SeatLabel:    GetSeatLabel(prefix, i),
			SeatNumber:   i,
			Status:       Seat_AVAILABLE,
		})
	}
	return seats
}

func GetSeatLabel(prefix string, counter int) string {
	return fmt.Sprintf("%s-%d", prefix, counter)
}

package models

type TicketTier struct {
	BaseModel
	EventID    string `gorm:"type:varchar(32);not null;uniqueIndex:idx_event_tier_name,priority:1"`
	Name       string `gorm:"type:varchar(80);not null;uniqueIndex:idx_event_tier_name,priority:2"`
	PriceCents int64  `gorm:"not null;check:price_cents >= 0"`

	Event Event       `gorm:"foreignKey:EventID"`
	Seats []EventSeat `gorm:"foreignKey:TicketTierID"`
}

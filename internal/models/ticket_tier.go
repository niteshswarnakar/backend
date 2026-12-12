package models

import (
	"strings"
)

type TicketTierName string

const (
	Tier_VIP       TicketTierName = "vip"
	Tier_FRONT_ROW TicketTierName = "front-row"
	Tier_GA        TicketTierName = "ga"
)

var TicketTierDisplayNames = map[TicketTierName]string{
	Tier_VIP:       "VIP",
	Tier_FRONT_ROW: "Front Row",
	Tier_GA:        "GA",
}

const (
	TierPrice_VIP       int64 = 100
	TierPrice_FRONT_ROW int64 = 50
	TierPrice_GA        int64 = 10
)

var TierPrices = map[TicketTierName]int64{
	Tier_VIP:       TierPrice_VIP,
	Tier_FRONT_ROW: TierPrice_FRONT_ROW,
	Tier_GA:        TierPrice_GA,
}

var TierSeatPrefixes = map[TicketTierName]string{
	Tier_VIP:       "VIP",
	Tier_FRONT_ROW: "FR",
	Tier_GA:        "GA",
}

func ParseTicketTierName(raw string) (TicketTierName, bool) {
	normalized := strings.ToUpper(strings.TrimSpace(raw))
	normalized = strings.NewReplacer("-", "_", " ", "_").Replace(normalized)

	switch normalized {
	case "VIP":
		return Tier_VIP, true
	case "FRONT_ROW", "FRONTROW", "FR":
		return Tier_FRONT_ROW, true
	case "GA", "GENERAL_ADMISSION", "GENERALADMISSION":
		return Tier_GA, true
	}
	return "", false
}

type TicketTier struct {
	BaseModel
	EventID     string         `gorm:"type:varchar(32);not null;uniqueIndex:idx_event_tier_name,priority:1"`
	Name        TicketTierName `gorm:"type:varchar(80);not null;uniqueIndex:idx_event_tier_name,priority:2"`
	PriceDollar int64          `gorm:"not null;check:price_dollar >= 0"`

	Event Event       `gorm:"foreignKey:EventID"`
	Seats []EventSeat `gorm:"foreignKey:TicketTierID"`
}

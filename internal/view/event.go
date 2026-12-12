package view

import (
	"time"

	"github.com/niteshswarnakar/ticket_booking_system/internal/models"
)

type CreateEventRequest struct {
	Name        string                   `json:"name"`
	Venue       string                   `json:"venue"`
	StartsAt    time.Time                `json:"starts_at"`
	TicketTiers []CreateEventTierRequest `json:"ticket_tiers"`
}

type EventResponse struct {
	ID          string               `json:"id"`
	Name        string               `json:"name"`
	Venue       string               `json:"venue"`
	StartsAt    time.Time            `json:"starts_at"`
	Status      models.EventStatus   `json:"status"`
	TicketTiers []TicketTierResponse `json:"ticket_tiers"`
}

type CreateEventTierRequest struct {
	Name      string `json:"name"`
	SeatCount int    `json:"seat_count"`
}

type TicketTierResponse struct {
	ID          string                `json:"id"`
	Name        models.TicketTierName `json:"name"`
	DisplayName string                `json:"display_name"`
	PriceDollar int64                 `json:"price_dollar"`
	SeatCount   int                   `json:"seat_count"`
}

type PlannedTier struct {
	Id        string
	Name      models.TicketTierName
	SeatCount int
}

type TierAvailability struct {
	Total       int `json:"total"`
	Available   int `json:"available"`
	Reserved    int `json:"reserved"`
	Sold        int `json:"sold"`
	Unavailable int `json:"unavailable"`
}

type EventTierDetail struct {
	ID           string                `json:"id"`
	Name         models.TicketTierName `json:"name"`
	DisplayName  string                `json:"display_name"`
	PriceDollar  int64                 `json:"price_dollar"`
	Availability TierAvailability      `json:"availability"`
}

type EventDetailResponse struct {
	ID          string             `json:"id"`
	Name        string             `json:"name"`
	Venue       string             `json:"venue"`
	StartsAt    time.Time          `json:"starts_at"`
	Status      models.EventStatus `json:"status"`
	TicketTiers []EventTierDetail  `json:"ticket_tiers"`
	Totals      TierAvailability   `json:"totals"`
}

type SeatView struct {
	ID         string                `json:"id"`
	Label      string                `json:"label"`
	Tier       models.TicketTierName `json:"tier"`
	SeatNumber int                   `json:"seat_number"`
	Status     models.SeatStatus     `json:"status"`
}

type EventSeatsResponse struct {
	Seats []SeatView        `json:"seats"`
	Tiers []EventTierDetail `json:"tiers"`
}

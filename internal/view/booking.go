package view

import (
	"time"

	"github.com/niteshswarnakar/ticket_booking_system/internal/models"
)

type CreateBookingRequest struct {
	EventID string   `json:"event_id"`
	SeatIDs []string `json:"seat_ids"`
}

type PayBookingRequest struct {
	CardLastFour string `json:"card_last_four"`
}

type SelectSeatRequest struct {
	SeatID string `json:"seat_id"`
}

type BookingSeatResponse struct {
	SeatID      string                `json:"seat_id"`
	Label       string                `json:"label"`
	Tier        models.TicketTierName `json:"tier"`
	PriceDollar int64                 `json:"price_dollar"`
}

type PaymentResponse struct {
	ID                   string               `json:"id"`
	Status               models.PaymentStatus `json:"status"`
	AmountDollar         int64                `json:"amount_dollar"`
	TransactionReference *string              `json:"transaction_reference,omitempty"`
}

type BookingResponse struct {
	ID                string                `json:"id"`
	BookingReference  string                `json:"booking_reference"`
	EventID           string                `json:"event_id"`
	UserID            string                `json:"user_id"`
	Status            models.BookingStatus  `json:"status"`
	TotalAmountDollar int64                 `json:"total_amount_dollar"`
	ExpiresAt         time.Time             `json:"expires_at"`
	Seats             []BookingSeatResponse `json:"seats"`
	Payments          []PaymentResponse     `json:"payments"`
}

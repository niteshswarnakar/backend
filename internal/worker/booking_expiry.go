package worker

import (
	"log"
	"time"

	"github.com/niteshswarnakar/ticket_booking_system/internal/api/services"
)

const DefaultBookingExpiryInterval = 5 * time.Second

type BookingExpiryWorker struct {
	bookingService services.IBookingService
	interval       time.Duration
}

func NewBookingExpiryWorker(bookingService services.IBookingService, interval time.Duration) *BookingExpiryWorker {
	if interval <= 0 {
		interval = DefaultBookingExpiryInterval
	}
	return &BookingExpiryWorker{
		bookingService: bookingService,
		interval:       interval,
	}
}

func (w *BookingExpiryWorker) Start() {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	log.Printf("booking expiry worker started (interval %s)", w.interval)
	for range ticker.C {
		w.runOnce()
	}
}

func (w *BookingExpiryWorker) runOnce() {
	n, err := w.bookingService.ExpireStaleBookings()
	if err != nil {
		log.Printf("booking expiry sweep failed: %v", err)
		return
	}
	if n > 0 {
		log.Printf("booking expiry sweep: released %d booking(s)", n)
	}
}

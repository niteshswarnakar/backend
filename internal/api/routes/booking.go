package routes

import (
	"github.com/labstack/echo/v4"
	"github.com/niteshswarnakar/ticket_booking_system/internal/api/handlers"
	"github.com/niteshswarnakar/ticket_booking_system/internal/api/repo"
	"github.com/niteshswarnakar/ticket_booking_system/internal/api/services"
	"gorm.io/gorm"
)

func NewBookingRoute(r *echo.Group, db *gorm.DB) {
	handler := handlers.NewBookingHandler(
		services.NewBookingService(repo.NewBookingRepo(db), repo.NewEventRepo(db)),
	)
	r.POST("/bookings", handler.CreateBooking)
	r.POST("/bookings/:id/seats", handler.SelectSeat)
	r.DELETE("/bookings/:id/seats/:seatId", handler.RemoveSeat)
	r.GET("/bookings/:id", handler.GetBooking)
	r.DELETE("/bookings/:id", handler.ReleaseBooking)
	r.POST("/bookings/:id/pay", handler.PayBooking)
}

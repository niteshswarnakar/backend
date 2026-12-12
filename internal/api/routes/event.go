package routes

import (
	"github.com/labstack/echo/v4"
	"github.com/niteshswarnakar/ticket_booking_system/internal/api/handlers"
	"github.com/niteshswarnakar/ticket_booking_system/internal/api/repo"
	"github.com/niteshswarnakar/ticket_booking_system/internal/api/services"
	"gorm.io/gorm"
)

func NewEventRoute(r *echo.Group, db *gorm.DB) {
	handler := handlers.NewEventHandler(services.NewEventService(repo.NewEventRepo(db)))
	r.POST("/events", handler.CreateEvent)
	r.GET("/events", handler.ListEvents)
	r.GET("/events/:id", handler.GetEventByID)
	r.GET("/events/:id/seats", handler.GetEventSeats)
}

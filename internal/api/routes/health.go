package routes

import (
	"github.com/labstack/echo/v4"
	"github.com/niteshswarnakar/ticket_booking_system/internal/api/handlers"
)

func NewHealthRoute(r *echo.Group) {
	r.GET("/health", handlers.NewHealthHandler().GetHealth)
}

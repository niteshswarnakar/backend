package routes

import (
	"github.com/labstack/echo/v4"
	"github.com/niteshswarnakar/ticket_booking_system/internal/api/handlers"
)

func NewOpenAPIRoute(r *echo.Group, spec []byte) {
	r.GET("/openapi.json", handlers.NewOpenAPIHandler(spec).GetOpenAPI)
}

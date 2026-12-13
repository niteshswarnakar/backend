package routes

import (
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

func RegisterRoutes(server *echo.Echo, db *gorm.DB, openAPISpec []byte) {
	group := server.Group("/api/v1")

	NewHealthRoute(group)
	NewOpenAPIRoute(group, openAPISpec)
	NewEventRoute(group, db)
	NewBookingRoute(group, db)
}

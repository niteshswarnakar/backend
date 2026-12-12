package routes

import (
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

func RegisterRoutes(server *echo.Echo, db *gorm.DB) {
	group := server.Group("/api/v1")

	NewHealthRoute(group)
	NewEventRoute(group, db)
}

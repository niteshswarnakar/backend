package routes

import "github.com/labstack/echo/v4"

func RegisterRoutes(server *echo.Echo) {
	group := server.Group("/api/v1")

	NewHealthRoute(group)
}

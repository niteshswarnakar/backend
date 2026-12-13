package middleware

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func InitCORS() echo.MiddlewareFunc {
	allowOrigins := []string{
		"http://localhost:3000",
		"http://localhost:5173",
		"*",
	}
	return middleware.CORSWithConfig(middleware.CORSConfig{
		// for testing purpose
		AllowOrigins: allowOrigins,
		AllowMethods: []string{
			http.MethodGet,
			http.MethodPost,
			http.MethodDelete,
		},
		AllowHeaders: []string{
			echo.HeaderOrigin,
			echo.HeaderContentType,
			echo.HeaderAccept,
			echo.HeaderAuthorization,
			"Idempotency-Key",
			"X-User-ID",
			"X-Request-ID",
		},

		AllowCredentials: true,
		MaxAge:           86400,
	})
}

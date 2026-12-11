package cmd

import (
	stdLog "log"

	"github.com/labstack/echo/v4"
	echoMiddleware "github.com/labstack/echo/v4/middleware"
	echoLog "github.com/labstack/gommon/log"
	"github.com/niteshswarnakar/ticket_booking_system/application"
	"github.com/niteshswarnakar/ticket_booking_system/internal/api/middleware"
	"github.com/niteshswarnakar/ticket_booking_system/internal/api/routes"
)

func Run() {
	app := application.NewApp()

	e := echo.New()
	e.Logger.SetLevel(echoLog.INFO)
	e.Use(middleware.InitCORS())
	e.Use(echoMiddleware.RequestLogger())

	routes.RegisterRoutes(e)

	if app.Env.APPLICATION_PORT == "" {
		app.Env.APPLICATION_PORT = "8080"
	}

	stdLog.Printf("server listening on :%s", app.Env.APPLICATION_PORT)
	if err := e.Start(":" + app.Env.APPLICATION_PORT); err != nil {
		stdLog.Fatalf("server failed: %v", err)
	}
}

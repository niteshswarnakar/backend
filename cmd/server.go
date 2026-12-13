package cmd

import (
	"log"
	stdLog "log"

	"github.com/labstack/echo/v4"
	echoLog "github.com/labstack/gommon/log"
	"github.com/niteshswarnakar/ticket_booking_system/application"
	"github.com/niteshswarnakar/ticket_booking_system/cmd/migrations"
	"github.com/niteshswarnakar/ticket_booking_system/internal/api/middleware"
	"github.com/niteshswarnakar/ticket_booking_system/internal/api/repo"
	"github.com/niteshswarnakar/ticket_booking_system/internal/api/routes"
	"github.com/niteshswarnakar/ticket_booking_system/internal/api/services"
	"github.com/niteshswarnakar/ticket_booking_system/internal/worker"
)

func Run(openAPISpec []byte) {
	app := application.NewApp()

	if err := migrations.AutoMigrate(app.Database); err != nil {
		log.Fatal(err)
	}

	if err := migrations.SeedDefaultEvent(app.Database); err != nil {
		log.Fatalf("seed default event: %v", err)
	}

	e := echo.New()
	e.Logger.SetLevel(echoLog.INFO)
	e.Use(middleware.InitCORS())
	e.Use(middleware.InitRequestLogger())

	routes.RegisterRoutes(e, app.Database.DB, openAPISpec)

	bookingService := services.NewBookingService(
		repo.NewBookingRepo(app.Database.DB),
		repo.NewEventRepo(app.Database.DB),
	)
	bookingExpiryWorker := worker.NewBookingExpiryWorker(bookingService, worker.DefaultBookingExpiryInterval)
	go bookingExpiryWorker.Start()

	if app.Env.APPLICATION_PORT == "" {
		app.Env.APPLICATION_PORT = "8080"
	}

	stdLog.Printf("server listening on :%s", app.Env.APPLICATION_PORT)
	if err := e.Start(":" + app.Env.APPLICATION_PORT); err != nil {
		stdLog.Fatalf("server failed: %v", err)
	}
}

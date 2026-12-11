package application

import (
	"github.com/niteshswarnakar/ticket_booking_system/infrastructure"
)

type App struct {
	Database *infrastructure.Database
	Env      *infrastructure.Env
}

func NewApp() *App {
	env := infrastructure.NewEnv()
	db, err := infrastructure.InitDatabase(env)
	if err != nil {
		panic(err)
	}

	return &App{
		Database: db,
		Env:      env,
	}
}

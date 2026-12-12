package migrations

import (
	"github.com/niteshswarnakar/ticket_booking_system/infrastructure"
	"github.com/niteshswarnakar/ticket_booking_system/internal/models"
)

func AutoMigrate(db *infrastructure.Database) error {
	if err := db.DB.AutoMigrate(
		&models.Event{},
		&models.EventSeat{},
		&models.TicketTier{},
		&models.Booking{},
		&models.BookingSeat{},
		&models.MockUser{},
		&models.Payment{},
	); err != nil {
		return err
	}

	return nil
}

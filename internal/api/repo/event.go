package repo

import (
	"time"

	"github.com/niteshswarnakar/ticket_booking_system/internal/models"
	"gorm.io/gorm"
)

type EventTierData struct {
	Name        models.TicketTierName
	PriceDollar int64
	SeatCount   int
}

type CreateEventData struct {
	Name     string
	Venue    string
	StartsAt time.Time
	Status   models.EventStatus
	Tiers    []EventTierData
}

type eventRepo struct {
	DB *gorm.DB
}

type IEventRepo interface {
	CreateEvent(data CreateEventData) (*models.Event, []models.TicketTier, error)
}

func NewEventRepo(db *gorm.DB) IEventRepo {
	return &eventRepo{DB: db}
}

func (r *eventRepo) CreateEvent(data CreateEventData) (*models.Event, []models.TicketTier, error) {
	var event models.Event
	createdTiers := make([]models.TicketTier, 0, len(data.Tiers))

	err := r.DB.Transaction(func(tx *gorm.DB) error {
		event = models.Event{
			Name:     data.Name,
			Venue:    data.Venue,
			StartsAt: data.StartsAt,
			Status:   data.Status,
		}
		if err := tx.Create(&event).Error; err != nil {
			return err
		}

		for _, t := range data.Tiers {
			tier := models.TicketTier{
				EventID:     event.ID,
				Name:        t.Name,
				PriceDollar: t.PriceDollar,
			}
			if err := tx.Create(&tier).Error; err != nil {
				return err
			}
			createdTiers = append(createdTiers, tier)

			seats := models.GenerateEventSeats(event.ID, tier.ID, t.Name, t.SeatCount)
			if err := tx.Create(&seats).Error; err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return nil, nil, err
	}

	return &event, createdTiers, nil
}

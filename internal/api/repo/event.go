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
	ListEvents() ([]models.Event, error)
	GetEventByID(id string) (*models.Event, error)
	GetSeatsByTier(tierID string) ([]models.EventSeat, error)
	TierSeatCounts(eventIDs []string) (map[string]map[models.SeatStatus]int, error)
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

func (r *eventRepo) ListEvents() ([]models.Event, error) {
	var events []models.Event
	err := r.DB.
		Preload("TicketTiers", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at")
		}).
		Order("starts_at ASC, id ASC").
		Find(&events).Error
	if err != nil {
		return nil, err
	}
	return events, nil
}

func (r *eventRepo) GetEventByID(id string) (*models.Event, error) {
	var event models.Event
	err := r.DB.
		Preload("TicketTiers", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at")
		}).
		Where("id = ?", id).
		First(&event).Error
	if err != nil {
		return nil, err
	}
	return &event, nil
}

// GetSeatsByTier returns one tier's seats in seat_number order.
// Plain column sort — no SQL functions needed.
func (r *eventRepo) GetSeatsByTier(tierID string) ([]models.EventSeat, error) {
	var seats []models.EventSeat
	err := r.DB.
		Where("ticket_tier_id = ?", tierID).
		Order("seat_number").
		Find(&seats).Error
	if err != nil {
		return nil, err
	}
	return seats, nil
}

type tierSeatCountRow struct {
	TicketTierID string
	Status       models.SeatStatus
	Count        int64
}

func (r *eventRepo) TierSeatCounts(eventIDs []string) (map[string]map[models.SeatStatus]int, error) {
	result := make(map[string]map[models.SeatStatus]int, len(eventIDs))
	if len(eventIDs) == 0 {
		return result, nil
	}

	var rows []tierSeatCountRow
	err := r.DB.
		Model(&models.EventSeat{}).
		Select("ticket_tier_id, status, COUNT(*) as count").
		Where("event_id IN ?", eventIDs).
		Group("ticket_tier_id, status").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	for _, row := range rows {
		if result[row.TicketTierID] == nil {
			result[row.TicketTierID] = make(map[models.SeatStatus]int)
		}
		result[row.TicketTierID][row.Status] = int(row.Count)
	}
	return result, nil
}

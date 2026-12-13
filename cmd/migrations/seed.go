package migrations

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/niteshswarnakar/ticket_booking_system/infrastructure"
	"github.com/niteshswarnakar/ticket_booking_system/internal/api/repo"
	"github.com/niteshswarnakar/ticket_booking_system/internal/models"
)

const (
	defaultEventName  = "Kathmandu Technological Hub Event"
	defaultEventVenue = "Kathmandu Technological Hub"
)

func SeedDefaultEvent(db *infrastructure.Database) error {
	return seedDefaultEvent(repo.NewEventRepo(db.DB))
}

func seedDefaultEvent(eventRepo repo.IEventRepo) error {
	events, err := eventRepo.ListEvents()
	if err != nil {
		return fmt.Errorf("seed default event: list events: %w", err)
	}
	for _, event := range events {
		if strings.EqualFold(strings.TrimSpace(event.Name), defaultEventName) &&
			strings.EqualFold(strings.TrimSpace(event.Venue), defaultEventVenue) {
			log.Printf("default event already exists (id=%s), skipping seed", event.ID)
			return nil
		}
	}

	created, _, err := eventRepo.CreateEvent(repo.CreateEventData{
		Name:     defaultEventName,
		Venue:    defaultEventVenue,
		StartsAt: time.Now().AddDate(0, 0, 30),
		Status:   models.Event_PUBLISHED,
		Tiers: []repo.EventTierData{
			{Name: models.Tier_VIP, PriceDollar: models.TierPrices[models.Tier_VIP], SeatCount: 20},
			{Name: models.Tier_FRONT_ROW, PriceDollar: models.TierPrices[models.Tier_FRONT_ROW], SeatCount: 30},
			{Name: models.Tier_GA, PriceDollar: models.TierPrices[models.Tier_GA], SeatCount: 50},
		},
	})
	if err != nil {
		return fmt.Errorf("seed default event: create event: %w", err)
	}

	log.Printf("seeded default event %q at %q (id=%s)", defaultEventName, defaultEventVenue, created.ID)
	return nil
}

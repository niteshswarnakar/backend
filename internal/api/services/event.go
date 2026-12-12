package services

import (
	"strings"

	"github.com/niteshswarnakar/ticket_booking_system/internal/api/repo"
	"github.com/niteshswarnakar/ticket_booking_system/internal/app_errors"
	"github.com/niteshswarnakar/ticket_booking_system/internal/models"
	"github.com/niteshswarnakar/ticket_booking_system/internal/view"
)

type eventService struct {
	repository repo.IEventRepo
}

type IEventService interface {
	CreateEvent(req *view.CreateEventRequest, plan []view.PlannedTier) (*view.EventResponse, error)
}

func NewEventService(repository repo.IEventRepo) IEventService {
	return &eventService{repository: repository}
}

func (s *eventService) CreateEvent(req *view.CreateEventRequest, plan []view.PlannedTier) (*view.EventResponse, error) {
	data := repo.CreateEventData{
		Name:     strings.TrimSpace(req.Name),
		Venue:    strings.TrimSpace(req.Venue),
		StartsAt: req.StartsAt,
		Status:   models.Event_PUBLISHED,
		Tiers:    make([]repo.EventTierData, 0, len(plan)),
	}
	for _, p := range plan {
		data.Tiers = append(data.Tiers, repo.EventTierData{
			Name:        p.Name,
			PriceDollar: models.TierPrices[p.Name],
			SeatCount:   p.SeatCount,
		})
	}

	event, tiers, err := s.repository.CreateEvent(data)
	if err != nil {
		return nil, app_errors.WithContextError("CreateEvent: repository failed", err)
	}

	return buildEventResponse(event, tiers, plan), nil
}

func buildEventResponse(event *models.Event, tiers []models.TicketTier, plan []view.PlannedTier) *view.EventResponse {
	tierResponses := make([]view.TicketTierResponse, 0, len(tiers))
	for i, tier := range tiers {
		tierResponses = append(tierResponses, view.TicketTierResponse{
			ID:          tier.ID,
			Name:        tier.Name,
			DisplayName: models.TicketTierDisplayNames[tier.Name],
			PriceDollar: tier.PriceDollar,
			SeatCount:   plan[i].SeatCount,
		})
	}

	return &view.EventResponse{
		ID:          event.ID,
		Name:        event.Name,
		Venue:       event.Venue,
		StartsAt:    event.StartsAt,
		Status:      event.Status,
		TicketTiers: tierResponses,
	}
}

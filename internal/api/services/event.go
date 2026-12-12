package services

import (
	"errors"
	"strings"

	"github.com/niteshswarnakar/ticket_booking_system/internal/api/repo"
	"github.com/niteshswarnakar/ticket_booking_system/internal/app_errors"
	"github.com/niteshswarnakar/ticket_booking_system/internal/models"
	"github.com/niteshswarnakar/ticket_booking_system/internal/view"
	"gorm.io/gorm"
)

type eventService struct {
	repository repo.IEventRepo
}

type IEventService interface {
	CreateEvent(req *view.CreateEventRequest, plan []view.PlannedTier) (*view.EventResponse, error)
	ListEvents() ([]view.EventDetailResponse, error)
	GetEventByID(id string) (*view.EventDetailResponse, error)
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

func (s *eventService) ListEvents() ([]view.EventDetailResponse, error) {
	events, err := s.repository.ListEvents()
	if err != nil {
		return nil, app_errors.WithContextError("ListEvents: repository failed", err)
	}

	eventIDs := make([]string, 0, len(events))
	for _, e := range events {
		eventIDs = append(eventIDs, e.ID)
	}

	counts, err := s.repository.TierSeatCounts(eventIDs)
	if err != nil {
		return nil, app_errors.WithContextError("ListEvents: seat counts failed", err)
	}

	items := make([]view.EventDetailResponse, 0, len(events))
	for i := range events {
		items = append(items, buildEventDetail(&events[i], counts))
	}
	return items, nil
}

func (s *eventService) GetEventByID(id string) (*view.EventDetailResponse, error) {
	event, err := s.repository.GetEventByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, app_errors.NewNotFoundError("event not found")
		}
		return nil, app_errors.WithContextError("GetEventByID: repository failed", err)
	}

	counts, err := s.repository.TierSeatCounts([]string{event.ID})
	if err != nil {
		return nil, app_errors.WithContextError("GetEventByID: seat counts failed", err)
	}

	detail := buildEventDetail(event, counts)
	return &detail, nil
}

func buildEventDetail(event *models.Event, counts map[string]map[models.SeatStatus]int) view.EventDetailResponse {
	tiers := make([]view.EventTierDetail, 0, len(event.TicketTiers))
	totals := view.TierAvailability{}

	for _, tier := range event.TicketTiers {
		avail := availabilityFromCounts(counts[tier.ID])
		tiers = append(tiers, view.EventTierDetail{
			ID:           tier.ID,
			Name:         tier.Name,
			DisplayName:  models.TicketTierDisplayNames[tier.Name],
			PriceDollar:  tier.PriceDollar,
			Availability: avail,
		})
		totals.Total += avail.Total
		totals.Available += avail.Available
		totals.Reserved += avail.Reserved
		totals.Sold += avail.Sold
		totals.Unavailable += avail.Unavailable
	}

	return view.EventDetailResponse{
		ID:          event.ID,
		Name:        event.Name,
		Venue:       event.Venue,
		StartsAt:    event.StartsAt,
		Status:      event.Status,
		TicketTiers: tiers,
		Totals:      totals,
	}
}

func availabilityFromCounts(byStatus map[models.SeatStatus]int) view.TierAvailability {
	avail := view.TierAvailability{
		Available:   byStatus[models.Seat_AVAILABLE],
		Reserved:    byStatus[models.Seat_RESERVED],
		Sold:        byStatus[models.Seat_SOLD],
		Unavailable: byStatus[models.Seat_UNAVAILABLE],
	}
	avail.Total = avail.Available + avail.Reserved + avail.Sold + avail.Unavailable
	return avail
}

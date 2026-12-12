package handlers

import (
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/niteshswarnakar/ticket_booking_system/internal/api/services"
	"github.com/niteshswarnakar/ticket_booking_system/internal/app_errors"
	"github.com/niteshswarnakar/ticket_booking_system/internal/models"
	"github.com/niteshswarnakar/ticket_booking_system/internal/response"
	"github.com/niteshswarnakar/ticket_booking_system/internal/validations"
	"github.com/niteshswarnakar/ticket_booking_system/internal/view"
	"github.com/niteshswarnakar/ticket_booking_system/utils"
)

const maxSeatsPerTier = 10000

type EventHandler struct {
	service services.IEventService
}

func NewEventHandler(service services.IEventService) *EventHandler {
	return &EventHandler{service: service}
}

func (h *EventHandler) CreateEvent(c echo.Context) error {
	req, err := view.Bind[view.CreateEventRequest](c)
	if err != nil {
		return response.ErrorResponse(c, err)
	}

	valErr := validations.ValidationCreateEventRequest(utils.RemovePointer(req))
	if valErr.IsError() {
		return response.ErrorResponse(c, app_errors.NewValidationError(valErr.Error()))
	}

	plan, err := prepareTier(req)
	if err != nil {
		return response.ErrorResponse(c, err)
	}

	resp, err := h.service.CreateEvent(req, plan)
	if err != nil {
		return response.ErrorResponse(c, err)
	}

	return response.SuccessResponse(c, resp)
}

func (h *EventHandler) ListEvents(c echo.Context) error {
	resp, err := h.service.ListEvents()
	if err != nil {
		return response.ErrorResponse(c, err)
	}
	return response.SuccessResponse(c, resp)
}

func (h *EventHandler) GetEventByID(c echo.Context) error {
	id, err := eventIDParam(c)
	if err != nil {
		return response.ErrorResponse(c, err)
	}

	resp, err := h.service.GetEventByID(id)
	if err != nil {
		return response.ErrorResponse(c, err)
	}
	return response.SuccessResponse(c, resp)
}

func (h *EventHandler) GetEventSeats(c echo.Context) error {
	id, err := eventIDParam(c)
	if err != nil {
		return response.ErrorResponse(c, err)
	}

	resp, err := h.service.GetEventSeats(id)
	if err != nil {
		return response.ErrorResponse(c, err)
	}
	return response.SuccessResponse(c, resp)
}

func eventIDParam(c echo.Context) (string, error) {
	id := c.Param("id")
	if strings.TrimSpace(id) == "" {
		return "", app_errors.NewBadRequestError("event id is required")
	}
	if _, err := uuid.Parse(id); err != nil {
		return "", app_errors.NewBadRequestError("invalid event id")
	}
	return id, nil
}

func prepareTier(req *view.CreateEventRequest) ([]view.PlannedTier, error) {
	seen := make(map[models.TicketTierName]bool, len(req.TicketTiers))
	plan := make([]view.PlannedTier, 0, len(req.TicketTiers))
	for _, t := range req.TicketTiers {
		slug, ok := models.ParseTicketTierName(t.Name)
		if !ok {
			return nil, app_errors.NewBadRequestError(fmt.Sprintf("unknown ticket tier %q", t.Name))
		}
		if seen[slug] {
			return nil, app_errors.NewBadRequestError(fmt.Sprintf("duplicate ticket tier %q", t.Name))
		}
		if t.SeatCount < 1 || t.SeatCount > maxSeatsPerTier {
			return nil, app_errors.NewBadRequestError(fmt.Sprintf("seat_count for tier %q must be between 1 and %d", t.Name, maxSeatsPerTier))
		}
		seen[slug] = true
		plan = append(plan, view.PlannedTier{Name: slug, SeatCount: t.SeatCount})
	}

	return plan, nil
}

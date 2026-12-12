package validations

import (
	"strings"

	"github.com/niteshswarnakar/ticket_booking_system/internal/app_errors"
	"github.com/niteshswarnakar/ticket_booking_system/internal/view"
)

func ValidationCreateEventRequest(req view.CreateEventRequest) *validationError {
	valErr := &validationError{}

	if strings.TrimSpace(req.Name) == "" {
		valErr.AddError(app_errors.NewValidationError("name is required"))
	}
	if len(req.Name) > 200 {
		valErr.AddError(app_errors.NewBadRequestError("name must be at most 200 characters"))
	}
	if strings.TrimSpace(req.Venue) == "" {
		valErr.AddError(app_errors.NewBadRequestError("venue is required"))
	}
	if len(req.Venue) > 200 {
		valErr.AddError(app_errors.NewBadRequestError("venue must be at most 200 characters"))
	}
	if req.StartsAt.IsZero() {
		valErr.AddError(app_errors.NewBadRequestError("starts_at is required"))
	}
	if len(req.TicketTiers) == 0 {
		valErr.AddError(app_errors.NewBadRequestError("ticket_tiers must contain at least one tier"))
	}

	return valErr
}

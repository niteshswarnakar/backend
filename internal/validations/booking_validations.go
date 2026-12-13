package validations

import (
	"strings"

	"github.com/google/uuid"
	"github.com/niteshswarnakar/ticket_booking_system/internal/app_errors"
	"github.com/niteshswarnakar/ticket_booking_system/internal/view"
)

const maxSeatsPerBooking = 50

func ValidationCreateBookingRequest(req view.CreateBookingRequest) *validationError {
	valErr := &validationError{}

	if strings.TrimSpace(req.EventID) == "" {
		valErr.AddError(app_errors.NewValidationError("event_id is required"))
	} else if _, err := uuid.Parse(req.EventID); err != nil {
		valErr.AddError(app_errors.NewValidationError("event_id must be a valid uuid"))
	}
	if len(req.SeatIDs) == 0 {
		valErr.AddError(app_errors.NewValidationError("seat_ids must contain at least one seat"))
	}
	if len(req.SeatIDs) > maxSeatsPerBooking {
		valErr.AddError(app_errors.NewValidationError("seat_ids must contain at most 50 seats"))
	}
	for _, id := range req.SeatIDs {
		if strings.TrimSpace(id) == "" {
			valErr.AddError(app_errors.NewValidationError("seat_ids must not contain blank ids"))
			break
		}
		if _, err := uuid.Parse(id); err != nil {
			valErr.AddError(app_errors.NewValidationError("seat_ids must be valid uuids"))
			break
		}
	}

	return valErr
}

func ValidationSelectSeatRequest(req view.SelectSeatRequest) *validationError {
	valErr := &validationError{}

	if strings.TrimSpace(req.SeatID) == "" {
		valErr.AddError(app_errors.NewValidationError("seat_id is required"))
	} else if _, err := uuid.Parse(req.SeatID); err != nil {
		valErr.AddError(app_errors.NewValidationError("seat_id must be a valid uuid"))
	}

	return valErr
}

func ValidationPayBookingRequest(req view.PayBookingRequest) *validationError {
	valErr := &validationError{}

	lastFour := strings.TrimSpace(req.CardLastFour)
	if lastFour == "" {
		valErr.AddError(app_errors.NewValidationError("card_last_four is required"))
	} else if len(lastFour) != 4 {
		valErr.AddError(app_errors.NewValidationError("card_last_four must be exactly 4 characters"))
	}

	return valErr
}

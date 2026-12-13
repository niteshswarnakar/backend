package handlers

import (
	"github.com/labstack/echo/v4"
	"github.com/niteshswarnakar/ticket_booking_system/internal/api/services"
	"github.com/niteshswarnakar/ticket_booking_system/internal/app_errors"
	"github.com/niteshswarnakar/ticket_booking_system/internal/response"
	"github.com/niteshswarnakar/ticket_booking_system/internal/validations"
	"github.com/niteshswarnakar/ticket_booking_system/internal/view"
	"github.com/niteshswarnakar/ticket_booking_system/utils"
)

type BookingHandler struct {
	service services.IBookingService
}

func NewBookingHandler(service services.IBookingService) *BookingHandler {
	return &BookingHandler{service: service}
}

func (h *BookingHandler) CreateBooking(c echo.Context) error {
	userID, err := view.RequiredHeader(c, "X-User-ID")
	if err != nil {
		return response.ErrorResponse(c, err)
	}
	idempotencyKey, err := view.RequiredHeader(c, "Idempotency-Key")
	if err != nil {
		return response.ErrorResponse(c, err)
	}

	req, err := view.Bind[view.CreateBookingRequest](c)
	if err != nil {
		return response.ErrorResponse(c, err)
	}

	valErr := validations.ValidationCreateBookingRequest(utils.RemovePointer(req))
	if valErr.IsError() {
		return response.ErrorResponse(c, app_errors.NewValidationError(valErr.Error()))
	}

	resp, err := h.service.CreateBooking(userID, idempotencyKey, req)
	if err != nil {
		return response.ErrorResponse(c, err)
	}
	return response.SuccessResponse(c, resp)
}

func (h *BookingHandler) SelectSeat(c echo.Context) error {
	userID, err := view.RequiredHeader(c, "X-User-ID")
	if err != nil {
		return response.ErrorResponse(c, err)
	}
	bookingID, err := view.BookingIDParam(c)
	if err != nil {
		return response.ErrorResponse(c, err)
	}

	req, err := view.Bind[view.SelectSeatRequest](c)
	if err != nil {
		return response.ErrorResponse(c, err)
	}

	valErr := validations.ValidationSelectSeatRequest(utils.RemovePointer(req))
	if valErr.IsError() {
		return response.ErrorResponse(c, app_errors.NewValidationError(valErr.Error()))
	}

	resp, err := h.service.SelectSeat(userID, bookingID, req.SeatID)
	if err != nil {
		return response.ErrorResponse(c, err)
	}
	return response.SuccessResponse(c, resp)
}

func (h *BookingHandler) RemoveSeat(c echo.Context) error {
	userID, err := view.RequiredHeader(c, "X-User-ID")
	if err != nil {
		return response.ErrorResponse(c, err)
	}
	bookingID, err := view.BookingIDParam(c)
	if err != nil {
		return response.ErrorResponse(c, err)
	}
	seatID, err := view.SeatIDParam(c)
	if err != nil {
		return response.ErrorResponse(c, err)
	}

	resp, err := h.service.RemoveSeat(userID, bookingID, seatID)
	if err != nil {
		return response.ErrorResponse(c, err)
	}
	return response.SuccessResponse(c, resp)
}

func (h *BookingHandler) ReleaseBooking(c echo.Context) error {
	userID, err := view.RequiredHeader(c, "X-User-ID")
	if err != nil {
		return response.ErrorResponse(c, err)
	}
	bookingID, err := view.BookingIDParam(c)
	if err != nil {
		return response.ErrorResponse(c, err)
	}

	resp, err := h.service.ReleaseBooking(userID, bookingID)
	if err != nil {
		return response.ErrorResponse(c, err)
	}
	return response.SuccessResponse(c, resp)
}

func (h *BookingHandler) GetBooking(c echo.Context) error {
	userID, err := view.RequiredHeader(c, "X-User-ID")
	if err != nil {
		return response.ErrorResponse(c, err)
	}
	id, err := view.BookingIDParam(c)
	if err != nil {
		return response.ErrorResponse(c, err)
	}

	resp, err := h.service.GetBooking(userID, id)
	if err != nil {
		return response.ErrorResponse(c, err)
	}
	return response.SuccessResponse(c, resp)
}

func (h *BookingHandler) PayBooking(c echo.Context) error {
	userID, err := view.RequiredHeader(c, "X-User-ID")
	if err != nil {
		return response.ErrorResponse(c, err)
	}
	id, err := view.BookingIDParam(c)
	if err != nil {
		return response.ErrorResponse(c, err)
	}

	req, err := view.Bind[view.PayBookingRequest](c)
	if err != nil {
		return response.ErrorResponse(c, err)
	}

	valErr := validations.ValidationPayBookingRequest(utils.RemovePointer(req))
	if valErr.IsError() {
		return response.ErrorResponse(c, app_errors.NewValidationError(valErr.Error()))
	}

	resp, err := h.service.PayBooking(userID, id, req)
	if err != nil {
		return response.ErrorResponse(c, err)
	}
	return response.SuccessResponse(c, resp)
}

package view

import (
	"strings"
	"uuid"

	"github.com/labstack/echo/v4"
	"github.com/niteshswarnakar/ticket_booking_system/internal/app_errors"
)

func Bind[T any](c echo.Context) (*T, error) {
	var req T
	if err := c.Bind(&req); err != nil {
		return nil, app_errors.NewBadRequestError("invalid request body")
	}
	return &req, nil
}

func BookingIDParam(c echo.Context) (string, error) {
	id := c.Param("id")
	if strings.TrimSpace(id) == "" {
		return "", app_errors.NewBadRequestError("booking id is required")
	}
	if _, err := uuid.Parse(id); err != nil {
		return "", app_errors.NewBadRequestError("invalid booking id")
	}
	return id, nil
}

func SeatIDParam(c echo.Context) (string, error) {
	id := c.Param("seatId")
	if strings.TrimSpace(id) == "" {
		return "", app_errors.NewBadRequestError("seat id is required")
	}
	if _, err := uuid.Parse(id); err != nil {
		return "", app_errors.NewBadRequestError("invalid seat id")
	}
	return id, nil
}

func RequiredHeader(c echo.Context, name string) (string, error) {
	value := strings.TrimSpace(c.Request().Header.Get(name))
	if value == "" {
		return "", app_errors.NewBadRequestError(name + " header is required")
	}
	return value, nil
}

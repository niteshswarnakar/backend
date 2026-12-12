package view

import (
	"github.com/labstack/echo/v4"
	"github.com/niteshswarnakar/ticket_booking_system/internal/app_errors"
)

func Bind[T any](c echo.Context) (*T, error) {
	var req T
	if err := c.Bind(&req); err != nil {
		return &req, app_errors.NewBadRequestError("invalid request body")
	}
	return &req, nil
}

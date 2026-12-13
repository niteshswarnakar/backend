package response

import (
	"net/http"
	"reflect"

	"github.com/labstack/echo/v4"
	"github.com/niteshswarnakar/ticket_booking_system/internal/app_errors"
	"github.com/sirupsen/logrus"
)

type Response struct {
	ErrorMessage string      `json:"message,omitempty"`
	Data         interface{} `json:"data,omitempty"`
	Error        bool        `json:"error"`
}

// for handled error create a handled response
func ErrorResponse(c echo.Context, err error) error {
	if app_errors.IsHandledError(err) {
		typeOfErr := reflect.TypeOf(err)
		if typeOfErr == reflect.TypeOf(app_errors.NewBadRequestError("")) {
			return c.JSON(http.StatusBadRequest, Response{ErrorMessage: err.Error(), Error: true})
		} else if typeOfErr == reflect.TypeOf(app_errors.NewNotFoundError("")) {
			return c.JSON(http.StatusNotFound, Response{ErrorMessage: err.Error(), Error: true})
		} else if typeOfErr == reflect.TypeOf(app_errors.NewUnauthorizedError("")) {
			return c.JSON(http.StatusUnauthorized, Response{ErrorMessage: err.Error(), Error: true})
		} else if typeOfErr == reflect.TypeOf(app_errors.NewInternalServerError("")) {
			return c.JSON(http.StatusInternalServerError, Response{ErrorMessage: err.Error(), Error: true})
		} else if typeOfErr == reflect.TypeOf(app_errors.NewValidationError("")) {
			return c.JSON(http.StatusNotAcceptable, Response{ErrorMessage: err.Error(), Error: true})
		} else if typeOfErr == reflect.TypeOf(app_errors.NewConflictError("")) {
			return c.JSON(http.StatusConflict, Response{ErrorMessage: err.Error(), Error: true})
		}
	}
	logrus.Error(err.Error())
	return c.JSON(http.StatusInternalServerError, Response{ErrorMessage: "Something Bad Happened", Error: true})
}

func SuccessResponse(c echo.Context, data interface{}) error {
	return c.JSON(http.StatusOK, Response{Data: data, Error: false})
}

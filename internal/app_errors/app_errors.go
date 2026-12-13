package app_errors

import (
	"errors"
	"fmt"
	"reflect"
	"runtime"
)

type badRequestError struct {
	message string
	code    int
}

type internalServerError struct {
	message string
	code    int
}

type notFoundError struct {
	message string
	code    int
}

type unauthorizedError struct {
	message string
	code    int
}

type validationError struct {
	message string
	code    int
}

type conflictError struct {
	message string
	code    int
}

func (e *badRequestError) Error() string {
	return e.message
}

func (e *internalServerError) Error() string {
	return e.message
}

func (e *notFoundError) Error() string {
	return e.message
}

func (e *unauthorizedError) Error() string {
	return e.message
}

func (e *validationError) Error() string {
	return e.message
}

func (e *conflictError) Error() string {
	return e.message
}

func NewBadRequestError(message string) error {
	return &badRequestError{message: message}
}

func NewInternalServerError(message string) error {
	return &internalServerError{message: message}
}

func NewNotFoundError(message string) error {
	return &notFoundError{message: message}
}

func NewUnauthorizedError(message string) error {
	return &unauthorizedError{message: message}
}

func NewValidationError(message string) error {
	return &validationError{message: message}
}

func NewConflictError(message string) error {
	return &conflictError{message: message}
}

func IsHandledError(err error) bool {
	typeOfErr := reflect.TypeOf(err)
	if typeOfErr == reflect.TypeOf(&badRequestError{}) ||
		typeOfErr == reflect.TypeOf(&internalServerError{}) ||
		typeOfErr == reflect.TypeOf(&notFoundError{}) ||
		typeOfErr == reflect.TypeOf(&unauthorizedError{}) ||
		typeOfErr == reflect.TypeOf(&validationError{}) ||
		typeOfErr == reflect.TypeOf(&conflictError{}) {
		return true
	}
	return false
}

func WrapError(current error, previous error) error {
	return errors.Join(current, previous)
}

func withContextError(callerNum int, context string, err error) error {
	_, file, line, _ := runtime.Caller(callerNum)
	return fmt.Errorf("%s:%d:%s\n%w", file, line, context, err)
}

func TransformError(err error, message string) error {
	if IsHandledError(err) {
		return err
	} else {
		return withContextError(2, message, err)
	}
}

func WithContextError(message string, err error) error {
	return withContextError(2, message, err)
}

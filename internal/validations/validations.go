package validations

import "strings"

type validationError struct {
	errors []error
}

func (e *validationError) Error() string {
	errs := []string{}
	for _, v := range e.errors {
		errs = append(errs, v.Error())
	}
	return strings.Join(errs, ", ")
}

func (e *validationError) IsError() bool {
	return len(e.errors) > 0
}

func (e *validationError) AddError(err error) {
	e.errors = append(e.errors, err)
}

func NewValidationErrors(errors []error) *validationError {
	return &validationError{errors: errors}
}

package errors

import "gin-quickstart/src/helpers"

type RegisterOptions string

const (
	URL RegisterOptions = "URL"
)

type NotFoundError struct {
	CustomError
}

func (notFoundError NotFoundError) Error() string {
	return notFoundError.Message
}

func NewNotFoundError(message string) *CustomError {
	return &CustomError{
		Status:  404,
		Name:    "NotFoundError",
		Message: helpers.GetDefaultValue(message, "Register not found").(string),
	}
}

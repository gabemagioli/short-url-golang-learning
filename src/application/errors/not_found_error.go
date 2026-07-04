package api_errors

type RegisterOptions string

const (
	URL RegisterOptions = "URL"
)

type NotFoundError struct {
	CustomError
	Register RegisterOptions
}

func (notFoundError *NotFoundError) Error() string {
	return notFoundError.Message
}

func (notFoundError *NotFoundError) Unwrap() error {
	return &notFoundError.CustomError
}

func NewNotFoundError(register RegisterOptions) *NotFoundError {
	customError := CustomError{
		Status:  404,
		Name:    "NotFoundError",
		Message: "Register not found",
	}
	return &NotFoundError{
		CustomError: customError,
		Register:    register,
	}
}

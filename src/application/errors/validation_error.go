package errors

type Fields struct {
	path   string
	fields interface{}
}

type ValidationError struct {
	CustomError
}

func (e *ValidationError) Error() string {
	return e.Message
}

func NewValidationError(fields Fields) error {
	return &CustomError{
		Message: "Invalid Fields",
		Name:    "ValidationError",
		Status:  400,
		Fields:  fields,
	}
}

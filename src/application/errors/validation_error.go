package errors

type Fields struct {
	path   string
	fields interface{}
}

type ValidationError struct {
	CustomError
	Fields []Fields
}

func (e *ValidationError) Error() string {
	return e.Message
}

func NewValidationError(fields []Fields) *ValidationError {
	customError := CustomError{
		Message: "Invalid Fields",
		Name:    "ValidationError",
		Status:  400,
	}
	return &ValidationError{
		CustomError: customError,
		Fields:      fields,
	}
}

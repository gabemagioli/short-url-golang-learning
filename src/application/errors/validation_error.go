package api_errors

type Fields struct {
	Path   string
	Fields any
}

type ValidationError struct {
	CustomError
	Fields []Fields
}

func (e *ValidationError) Error() string {
	return e.Message
}

func (e *ValidationError) Unwrap() error {
	return &e.CustomError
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

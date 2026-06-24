package errors

type DomainErrorCodes = string

const (
	URL001 DomainErrorCodes = "URL001"
)

type DomainErrorBody struct {
	Code    DomainErrorCodes
	Message string
}

type DomainError struct {
	CustomError
	Code DomainErrorCodes
}

func (e *DomainError) Error() string {
	return e.Message
}

func NewDomainError(code string) *DomainError {
	domainErrorCodes := map[string]DomainErrorBody{
		"URL001": DomainErrorBody{
			Code:    "URL001",
			Message: "Unable to generate short URL",
		},
	}

	customError := CustomError{
		Status:  400,
		Name:    "DomainError",
		Message: domainErrorCodes[code].Message,
	}

	return &DomainError{
		CustomError: customError,
		Code:        domainErrorCodes[code].Code,
	}
}

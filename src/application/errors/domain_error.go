package api_errors

type DomainErrorCodes = string

const (
	URL001 DomainErrorCodes = "URL001"
	DB001  DomainErrorCodes = "DB001"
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

func (e *DomainError) Unwrap() error {
	return &e.CustomError
}

func NewDomainError(code string) *DomainError {
	domainErrorCodes := map[string]DomainErrorBody{
		"URL001": {
			Code:    "URL001",
			Message: "Unable to generate short URL",
		},
		"DB001": {
			Code:    "DB001",
			Message: "Unable to register in database",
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

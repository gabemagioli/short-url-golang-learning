package url_validator

import (
	"gin-quickstart/src/application/errors"

	"github.com/go-playground/validator"
)

type CreateUrlValidator struct {
	LongUrl string `validate:"required,url"`
}

func (v *CreateUrlValidator) Validate(params CreateUrlValidator) (*CreateUrlValidator, error) {
	validate := validator.New()

	validatedResult := CreateUrlValidator{
		LongUrl: params.LongUrl,
	}

	if err := validate.Struct(validatedResult); err != nil {
		return nil, errors.NewValidationError([]errors.Fields{})
	}

	return &validatedResult, nil
}

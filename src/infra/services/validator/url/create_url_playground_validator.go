package url_validator

import (
	"gin-quickstart/src/application/errors"
	"gin-quickstart/src/application/usecases/url"

	"github.com/go-playground/validator"
)

type CreateUrlValidator struct {
	LongUrl string `validate:"required,url"`
}

func (v *CreateUrlValidator) Validate(params url.CreateUrlInput) (*url.CreateUrlInput, error) {
	validate := validator.New()

	internal := CreateUrlValidator{
		LongUrl: params.LongUrl,
	}

	if err := validate.Struct(internal); err != nil {
		errorFields := make([]errors.Fields, 0)
		errorFields = append(errorFields, errors.Fields{
			Path: "longUrl",
			Fields: struct {
				Path    string
				Message string
			}{Path: "longUrl", Message: "Invalid url"},
		})
		return nil, errors.NewValidationError(errorFields)
	}

	return &params, nil
}

package url_validator

import (
	api_errors "gin-quickstart/src/application/errors"
	"gin-quickstart/src/application/usecases/url"

	"github.com/go-playground/validator"
)

type CreateUrlValidator struct {
	LongUrl string `validate:"required,url" json:"longUrl"`
}

func (v *CreateUrlValidator) Validate(params url.CreateUrlInput) (*url.CreateUrlInput, error) {
	validate := validator.New()

	internal := CreateUrlValidator{
		LongUrl: params.LongUrl,
	}

	if err := validate.Struct(internal); err != nil {
		errorFields := make([]api_errors.Fields, 0)
		errorFields = append(errorFields, api_errors.Fields{
			Path: "longUrl",
			Fields: struct {
				Path    string
				Message string
			}{Path: "longUrl", Message: "Invalid url"},
		})
		return nil, api_errors.NewValidationError(errorFields)
	}

	return &params, nil
}

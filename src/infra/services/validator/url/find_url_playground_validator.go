package url_validator

import (
	api_errors "gin-quickstart/src/application/errors"
	urluc "gin-quickstart/src/application/usecases/url"

	"github.com/go-playground/validator"
)

type FindUrlPlaygroundValidator struct {
	ID       *string `validate:"omitempty,uuid"`
	LongUrl  *string `validate:"omitempty,url"`
	ShortUrl *string `validate:"omitempty,url"`
}

func (v *FindUrlPlaygroundValidator) Validate(params urluc.Input) (*urluc.Input, error) {
	if params.ID == nil && params.LongUrl == nil && params.ShortUrl == nil {
		return nil, api_errors.NewValidationError([]api_errors.Fields{
			{
				Path: "id",
				Fields: struct {
					Path    string
					Message string
				}{Path: "id", Message: "at least one search field is required"},
			},
		})
	}

	internal := FindUrlPlaygroundValidator{
		ID:       params.ID,
		LongUrl:  params.LongUrl,
		ShortUrl: params.ShortUrl,
	}

	validate := validator.New()
	if err := validate.Struct(internal); err != nil {
		errorFields := make([]api_errors.Fields, 0)
		for _, fe := range err.(validator.ValidationErrors) {
			switch fe.Field() {
			case "ID":
				v.AddInvalidField(&errorFields, "id", "Invalid uuid")
			case "LongUrl":
				v.AddInvalidField(&errorFields, "longUrl", "Invalid url")
			case "ShortUrl":
				v.AddInvalidField(&errorFields, "shortUrl", "Invalid url")
			}
		}
		return nil, api_errors.NewValidationError(errorFields)
	}

	return &params, nil
}

func (v *FindUrlPlaygroundValidator) AddInvalidField(slice *[]api_errors.Fields, path string, message string) {
	*slice = append(*slice, api_errors.Fields{
		Path: path,
		Fields: struct {
			Path    string
			Message string
		}{Path: path, Message: message},
	})
}

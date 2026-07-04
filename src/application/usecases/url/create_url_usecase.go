package url

import (
	"fmt"
	"gin-quickstart/src/application/services/repositories"
	"gin-quickstart/src/application/services/validator"
	"gin-quickstart/src/domain"
)

type CreateUrlInput struct {
	LongUrl string `json:"longUrl"`
}

type CreateUrlUsecase struct {
	Validator     validator.Validator[CreateUrlInput]
	UrlRepository repositories.UrlRepository
}

func NewCreateUrlUsecase(v validator.Validator[CreateUrlInput], repo repositories.UrlRepository) *CreateUrlUsecase {
	return &CreateUrlUsecase{
		Validator:     v,
		UrlRepository: repo,
	}
}

func (u *CreateUrlUsecase) Execute(params CreateUrlInput) (*domain.Url, error) {
	_, err := u.Validator.Validate(params)
	if err != nil {
		fmt.Printf("Error Validating data")
		return nil, err
	}

	url := domain.Url{}
	shortUrl, err := url.GenerateShortUrl(params.LongUrl)
	if err != nil {
		fmt.Printf("Error generating short URL")
		return nil, err
	}

	url = domain.Url{
		LongUrl:  params.LongUrl,
		ShortUrl: shortUrl,
	}
	createdUrl, err := u.UrlRepository.Create(&url)
	if err != nil {
		fmt.Printf("Error Creating URL on database")
		return nil, err
	}

	return createdUrl, nil
}

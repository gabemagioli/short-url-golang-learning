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
	Url           domain.Url
}

func (u *CreateUrlUsecase) Execute(params CreateUrlInput) (*domain.Url, error) {
	_, err := u.Validator.Validate(params)
	if err != nil {
		fmt.Printf("Error Validating data")
		return nil, err
	}

	shortUrl := u.Url.GenerateShortUrl(params.LongUrl)
	createdUrl, err := u.UrlRepository.Create(&domain.Url{
		LongUrl:  params.LongUrl,
		ShortUrl: &shortUrl,
	})
	if err != nil {
		fmt.Printf("Error Creating URL on database")
		return nil, err
	}

	return createdUrl, nil
}

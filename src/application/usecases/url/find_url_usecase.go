package url

import (
	"gin-quickstart/src/application/services/repositories"
	"gin-quickstart/src/application/services/validator"
)

type FindUrlUsecase struct {
	Validator     validator.Validator[Input]
	UrlRepository repositories.UrlRepository
}

type Input struct {
	ID       *string `json:"id"`
	LongUrl  *string `json:"longUrl"`
	ShortUrl *string `json:"shortUrl"`
}

func (u *FindUrlUsecase) Execute(params Input) any {
	return "Not implemented"
}

package url

import (
	"gin-quickstart/src/application/services/repositories"
	"gin-quickstart/src/application/services/validator"
	"gin-quickstart/src/domain"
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

func NewFindUrlUsecase(v validator.Validator[Input], repo repositories.UrlRepository) *FindUrlUsecase {
	return &FindUrlUsecase{
		Validator:     v,
		UrlRepository: repo,
	}
}

func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func (u *FindUrlUsecase) Execute(params Input) (*domain.Url, error) {
	validatedInput, err := u.Validator.Validate(params)
	if err != nil {
		return nil, err
	}

	foundUrl, err := u.UrlRepository.FindBy(&repositories.FindByInput{
		ID:       derefStr(validatedInput.ID),
		ShortUrl: derefStr(validatedInput.ShortUrl),
		LongUrl:  derefStr(validatedInput.LongUrl),
	})
	if err != nil {
		return nil, err
	}

	return foundUrl, nil
}

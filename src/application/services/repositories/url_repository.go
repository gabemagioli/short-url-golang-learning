package repositories

import "gin-quickstart/src/domain"

type FindByInput struct {
	ID       string
	ShortUrl string
	LongUrl  string
}

type UrlRepository interface {
	Create(params *domain.Url) (*domain.Url, error)
	FindBy(params *FindByInput) (*domain.Url, error)
}

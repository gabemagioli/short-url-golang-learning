package url_repository

import (
	"gin-quickstart/src/application/errors"
	"gin-quickstart/src/application/services/repositories"
	"gin-quickstart/src/domain"

	"gorm.io/gorm"
)

type UrlGormRepository struct {
	db *gorm.DB
}

func (db *UrlGormRepository) Create(params *domain.Url) (*domain.Url, error) {
	url := domain.Url{
		LongUrl:  params.LongUrl,
		ShortUrl: params.ShortUrl,
	}

	if err := db.db.Create(&url).Error; err != nil {
		return nil, errors.NewDomainError("DB001")
	}

	return &domain.Url{
		LongUrl:  params.LongUrl,
		ShortUrl: params.ShortUrl,
	}, nil
}

func (db *UrlGormRepository) FindBy(params *repositories.FindByInput) (*domain.Url, error) {
	var url domain.Url
	if err := db.db.Where("short_url = ?", params.ShortUrl).Where("long_url = ?", params.LongUrl).Where("id = ?", params.ID).Find(&url).Error; err != nil {
		return nil, errors.NewNotFoundError("URL")
	}

	return &url, nil
}

package url_repository

import (
	api_errors "gin-quickstart/src/application/errors"
	"gin-quickstart/src/application/services/repositories"
	"gin-quickstart/src/domain"
	"gin-quickstart/src/infra/orm/gorm/entities"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UrlGormRepository struct {
	db *gorm.DB
}

func NewUrlGormRepository(db *gorm.DB) *UrlGormRepository {
	return &UrlGormRepository{
		db: db,
	}
}

func (db *UrlGormRepository) Create(params *domain.Url) (*domain.Url, error) {
	url := entities.UrlEntity{
		ID:        uuid.NewString(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		LongUrl:   params.LongUrl,
		ShortUrl:  *params.ShortUrl,
	}

	if err := db.db.Create(&url).Error; err != nil {
		return nil, api_errors.NewDomainError("DB001")
	}

	return &domain.Url{
		BaseDomain: domain.BaseDomain{
			ID:        url.ID,
			CreatedAt: url.CreatedAt,
			UpdatedAt: url.UpdatedAt,
			DeletedAt: url.DeletedAt,
		},
		LongUrl:  url.LongUrl,
		ShortUrl: &url.ShortUrl,
	}, nil
}

func (db *UrlGormRepository) FindBy(params *repositories.FindByInput) (*domain.Url, error) {
	var url domain.Url
	query := db.db
	if params.ID != "" {
		query = query.Where("id = ?", params.ID)
	}
	if params.LongUrl != "" {
		query = query.Where("long_url = ?", params.LongUrl)
	}
	if params.ShortUrl != "" {
		query = query.Where("short_url = ?", params.ShortUrl)
	}
	if err := query.First(&url).Error; err != nil {
		return nil, api_errors.NewNotFoundError("URL")
	}

	return &url, nil
}

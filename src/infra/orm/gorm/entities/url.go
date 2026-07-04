package entities

import (
	"time"
)

type UrlEntity struct {
	ID        string     `gorm:"column:id;primaryKey;default:gen_random_uuid()"`
	CreatedAt time.Time  `gorm:"column:created_at;not null;default:now()"`
	UpdatedAt time.Time  `gorm:"column:updated_at;not null;default:now()"`
	DeletedAt *time.Time `gorm:"column:deleted_at"`
	LongUrl   string     `gorm:"column:long_url;type:varchar; not null"`
	ShortUrl  string     `gorm:"column:short_url;type:varchar;unique;not null"`
}

func (*UrlEntity) TableName() string {
	return "urls"
}

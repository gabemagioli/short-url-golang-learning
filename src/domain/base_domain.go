package domain

import "time"

type BaseDomain struct {
	Id        string
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

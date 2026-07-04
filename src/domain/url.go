package domain

import (
	"fmt"
	api_errors "gin-quickstart/src/application/errors"
	"strings"
	"time"
)

type Url struct {
	BaseDomain
	LongUrl  string
	ShortUrl *string
}

func (u *Url) SetOriginalUrl(url string) {
	u.LongUrl = url
}

func (u *Url) SetShortUrl(url *string) {
	u.ShortUrl = url
}

func (u *Url) GenerateShortUrl(originalUrl string) (*string, error) {
	var baseUrl string
	if !strings.Contains(originalUrl, ".com.br") {
		baseUrl = strings.SplitAfter(originalUrl, ".com")[0]
	} else if strings.Contains(originalUrl, ".br") {
		baseUrl = strings.SplitAfter(originalUrl, ".br")[0]
	} else {
		return nil, api_errors.NewValidationError([]api_errors.Fields{{
			Path: "originalUrl",
			Fields: struct {
				Path    string
				Message string
			}{
				Path:    "originalUrl",
				Message: "Error generating short url",
			},
		},
		})
	}

	timestampCode := time.Now().Unix()
	shortUrl := baseUrl + fmt.Sprintf("/%d", timestampCode)

	return &shortUrl, nil
}

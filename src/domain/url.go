package domain

import (
	"fmt"
	"strings"
	"time"
)

type Url struct {
	BaseDomain
	OriginalUrl string
	ShortUrl    *string
}

func (u *Url) SetOriginalUrl(url string) {
	u.OriginalUrl = url
}

func (u *Url) SetShortUrl(url *string) {
	u.ShortUrl = url
}

func (u *Url) GenerateShortUrl(originalUrl string) string {
	var baseUrl string
	if !strings.Contains(originalUrl, ".com.br") {
		baseUrl = strings.SplitAfter(originalUrl, ".com")[0]
	} else {
		baseUrl = strings.SplitAfter(originalUrl, ".br")[0]
	}

	timestampCode := time.Now().Unix()
	shortUrl := baseUrl + fmt.Sprintf("%d", timestampCode)

	return shortUrl
}

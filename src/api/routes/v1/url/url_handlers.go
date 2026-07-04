package url_handler

import (
	"gin-quickstart/src/application/services/repositories"
	url_validator "gin-quickstart/src/infra/services/validator/url"

	"github.com/gin-gonic/gin"
)

func RegisterUrlHandlers(group *gin.RouterGroup, repo repositories.UrlRepository) {
	createUrlHandler := NewCreateUrlHandler(&url_validator.CreateUrlValidator{}, repo)
	findUrlHandler := NewFindUrlHandler(&url_validator.FindUrlPlaygroundValidator{}, repo)

	group.POST("/create", createUrlHandler.CreateUrlHandler)
	group.GET("/find", findUrlHandler.FindUrlHandler)
}

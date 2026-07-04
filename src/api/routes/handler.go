package routes

import (
	"gin-quickstart/src/api/middlewares"
	url_handler "gin-quickstart/src/api/routes/v1/url"
	url_repository "gin-quickstart/src/infra/orm/gorm/repositories/url"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterRoutes(database *gorm.DB) *gin.Engine {
	router := gin.Default()

	router.Use(middlewares.ErrorHandlerMiddleware())

	router.GET("/health", health)

	urlRepository := url_repository.NewUrlGormRepository(database)
	urlGroup := router.Group("/url")
	url_handler.RegisterUrlHandlers(urlGroup, urlRepository)

	return router
}

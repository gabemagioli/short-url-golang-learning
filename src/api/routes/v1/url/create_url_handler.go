package url_handler

import (
	"gin-quickstart/src/application/services/repositories"
	"gin-quickstart/src/application/services/validator"
	"gin-quickstart/src/application/usecases/url"
	"net/http"

	"github.com/gin-gonic/gin"
)

type InitiateCreateUrlHandler struct {
	Usecase *url.CreateUrlUsecase
}

func NewCreateUrlHandler(v validator.Validator[url.CreateUrlInput], repo repositories.UrlRepository) *InitiateCreateUrlHandler {
	return &InitiateCreateUrlHandler{
		Usecase: url.NewCreateUrlUsecase(v, repo),
	}
}

type httpStatusError interface {
	HTTPStatus() int
}

func (h *InitiateCreateUrlHandler) CreateUrlHandler(c *gin.Context) {
	var body url.CreateUrlInput

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	output, err := h.Usecase.Execute(body)
	if err != nil {
		status := http.StatusInternalServerError
		if statusErr, ok := err.(httpStatusError); ok {
			status = statusErr.HTTPStatus()
		}
		c.JSON(status, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, output)
}

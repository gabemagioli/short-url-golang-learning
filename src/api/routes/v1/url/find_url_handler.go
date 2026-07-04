package url_handler

import (
	"gin-quickstart/src/application/services/repositories"
	"gin-quickstart/src/application/services/validator"
	"gin-quickstart/src/application/usecases/url"
	"net/http"

	"github.com/gin-gonic/gin"
)

type InitiateFindUrlHandler struct {
	Usecase *url.FindUrlUsecase
}

func NewFindUrlHandler(v validator.Validator[url.Input], repo repositories.UrlRepository) *InitiateFindUrlHandler {
	return &InitiateFindUrlHandler{
		Usecase: url.NewFindUrlUsecase(v, repo),
	}
}

func (h *InitiateFindUrlHandler) FindUrlHandler(c *gin.Context) {
	var body url.Input
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	output, err := h.Usecase.Execute(body)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, output)
}

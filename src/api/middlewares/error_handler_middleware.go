package middlewares

import (
	"errors"
	"fmt"
	api_errors "gin-quickstart/src/application/errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator"
)

type ErrorMsg struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

var errorMessages = map[string]string{
	"required":  "The field %s is required",
	"uuid":      "The field %s must be a valid uuid",
	"not_blank": "The field %s must not be only blank spaces",
}

func getErrorMsg(fe validator.FieldError) string {
	tag := fe.Tag()
	field := fe.StructNamespace()

	if msg, ok := errorMessages[tag]; ok {
		if tag == "cpf" || tag == "cnpj" || tag == "cpnj_or_cpf" {
			return fmt.Sprintf(msg, field, fe.Value())
		}
		if fe.Param() != "" {
			return fmt.Sprintf(msg, field, fe.Param())
		}
		return fmt.Sprintf(msg, field)
	}

	return fmt.Sprintf("Erro de validação no campo %s: %s", fe.Field(), tag)
}

func ErrorHandlerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) > 0 {
			err := c.Errors.Last().Err
			handleError(c, err)
		}
	}
}

func handleError(c *gin.Context, err error) {
	var apiErr *api_errors.CustomError

	if errors.As(err, &apiErr) {
		responseStruct := createResponseStruct(apiErr)
		c.JSON(apiErr.Status, responseStruct)
		return
	}

	var ve validator.ValidationErrors
	if errors.As(err, &ve) {
		out := make([]ErrorMsg, len(ve))
		for i, fe := range ve {
			out[i] = ErrorMsg{fe.Field(), getErrorMsg(fe)}
		}
		c.JSON(http.StatusBadRequest, gin.H{"type": "ValidationError", "message": "Invalid Attributes", "errors": out})
		return
	}

	c.JSON(http.StatusInternalServerError, gin.H{"type": "Unavailable service", "message": c.Errors.Last().Error()})
}

func createResponseStruct(apiErr *api_errors.CustomError) gin.H {
	responseStruct := gin.H{
		"type":    apiErr.Name,
		"message": apiErr.Message,
	}
	responseStruct["message"] = apiErr.Message
	responseStruct["name"] = apiErr.Name

	return responseStruct
}

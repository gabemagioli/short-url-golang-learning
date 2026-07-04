package middlewares_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"gin-quickstart/src/api/middlewares"
	api_errors "gin-quickstart/src/application/errors"

	"github.com/gin-gonic/gin"
)

func performErroringRequest(err error) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(middlewares.ErrorHandlerMiddleware())
	router.GET("/test", func(c *gin.Context) {
		c.Error(err)
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	return w
}

func TestErrorHandlerMiddleware_NotFoundError_Returns404(t *testing.T) {
	w := performErroringRequest(api_errors.NewNotFoundError(api_errors.URL))

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d, body=%s", http.StatusNotFound, w.Code, w.Body.String())
	}
}

func TestErrorHandlerMiddleware_DomainError_ReturnsItsStatus(t *testing.T) {
	domainErr := api_errors.NewDomainError("DB001")
	w := performErroringRequest(domainErr)

	if w.Code != domainErr.Status {
		t.Fatalf("expected status %d, got %d, body=%s", domainErr.Status, w.Code, w.Body.String())
	}
}

func TestErrorHandlerMiddleware_ValidationError_ReturnsItsStatus(t *testing.T) {
	validationErr := api_errors.NewValidationError([]api_errors.Fields{{Path: "longUrl"}})
	w := performErroringRequest(validationErr)

	if w.Code != validationErr.Status {
		t.Fatalf("expected status %d, got %d, body=%s", validationErr.Status, w.Code, w.Body.String())
	}
}

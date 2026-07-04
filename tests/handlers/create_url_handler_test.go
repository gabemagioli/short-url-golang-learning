package handlers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	url_handler "gin-quickstart/src/api/routes/v1/url"
	api_errors "gin-quickstart/src/application/errors"
	"gin-quickstart/src/application/services/repositories"
	"gin-quickstart/src/application/usecases/url"
	"gin-quickstart/src/domain"

	"github.com/gin-gonic/gin"
)

type mockHandlerValidator struct {
	result *url.CreateUrlInput
	err    error
}

func (m *mockHandlerValidator) Validate(input url.CreateUrlInput) (*url.CreateUrlInput, error) {
	return m.result, m.err
}

type mockHandlerRepository struct {
	result *domain.Url
	err    error

	findResult *domain.Url
	findErr    error
}

func (m *mockHandlerRepository) Create(params *domain.Url) (*domain.Url, error) {
	return m.result, m.err
}

func (m *mockHandlerRepository) FindBy(params *repositories.FindByInput) (*domain.Url, error) {
	return m.findResult, m.findErr
}

func ptr(s string) *string { return &s }

func performCreateUrlRequest(handler *url_handler.InitiateCreateUrlHandler, body string) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)

	req := httptest.NewRequest(http.MethodPost, "/url", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	handler.CreateUrlHandler(c)

	return w
}

func TestCreateUrlHandler_Success_Returns201WithCreatedUrl(t *testing.T) {
	createdUrl := &domain.Url{LongUrl: "https://testing.com", ShortUrl: ptr("https://testing.com/123")}

	handler := url_handler.NewCreateUrlHandler(
		&mockHandlerValidator{result: &url.CreateUrlInput{LongUrl: "https://testing.com"}},
		&mockHandlerRepository{result: createdUrl},
	)

	w := performCreateUrlRequest(handler, `{"longUrl":"https://testing.com"}`)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d, body=%s", http.StatusCreated, w.Code, w.Body.String())
	}

	var got domain.Url
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to unmarshal response body: %v, body=%s", err, w.Body.String())
	}
	if got.LongUrl != createdUrl.LongUrl {
		t.Fatalf("expected LongUrl %q, got %q", createdUrl.LongUrl, got.LongUrl)
	}
	if got.ShortUrl == nil || *got.ShortUrl != *createdUrl.ShortUrl {
		t.Fatalf("expected ShortUrl %v, got %v", createdUrl.ShortUrl, got.ShortUrl)
	}
}

func TestCreateUrlHandler_ValidationError_ReturnsErrorStatusWithoutCallingRepository(t *testing.T) {
	validationErr := api_errors.NewValidationError([]api_errors.Fields{{Path: "longUrl"}})
	repo := &mockHandlerRepository{result: &domain.Url{}}

	handler := url_handler.NewCreateUrlHandler(
		&mockHandlerValidator{err: validationErr},
		repo,
	)

	w := performCreateUrlRequest(handler, `{"longUrl":"not-a-url"}`)

	if w.Code != validationErr.Status {
		t.Fatalf("expected status %d, got %d, body=%s", validationErr.Status, w.Code, w.Body.String())
	}
}

func TestCreateUrlHandler_RepositoryError_ReturnsErrorStatus(t *testing.T) {
	repoErr := api_errors.NewDomainError("DB001")

	handler := url_handler.NewCreateUrlHandler(
		&mockHandlerValidator{result: &url.CreateUrlInput{LongUrl: "https://testing.com"}},
		&mockHandlerRepository{err: repoErr},
	)

	w := performCreateUrlRequest(handler, `{"longUrl":"https://testing.com"}`)

	if w.Code != repoErr.Status {
		t.Fatalf("expected status %d, got %d, body=%s", repoErr.Status, w.Code, w.Body.String())
	}
}

func TestCreateUrlHandler_InvalidJSONBody_Returns400(t *testing.T) {
	handler := url_handler.NewCreateUrlHandler(
		&mockHandlerValidator{result: &url.CreateUrlInput{}},
		&mockHandlerRepository{},
	)

	w := performCreateUrlRequest(handler, `{"longUrl":`)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d, body=%s", http.StatusBadRequest, w.Code, w.Body.String())
	}
}

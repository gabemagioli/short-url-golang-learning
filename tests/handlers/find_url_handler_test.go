package handlers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"gin-quickstart/src/api/middlewares"
	url_handler "gin-quickstart/src/api/routes/v1/url"
	api_errors "gin-quickstart/src/application/errors"
	"gin-quickstart/src/application/usecases/url"
	"gin-quickstart/src/domain"

	"github.com/gin-gonic/gin"
)

type mockFindHandlerValidator struct {
	result *url.Input
	err    error
}

func (m *mockFindHandlerValidator) Validate(input url.Input) (*url.Input, error) {
	return m.result, m.err
}

func performFindUrlRequest(handler *url_handler.InitiateFindUrlHandler, body string) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(middlewares.ErrorHandlerMiddleware())
	router.GET("/url/find", handler.FindUrlHandler)

	req := httptest.NewRequest(http.MethodGet, "/url/find", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	return w
}

func TestFindUrlHandler_Success_Returns200WithFoundUrl(t *testing.T) {
	foundUrl := &domain.Url{LongUrl: "https://testing.com", ShortUrl: ptr("https://testing.com/123")}
	id := "550e8400-e29b-41d4-a716-446655440000"

	handler := url_handler.NewFindUrlHandler(
		&mockFindHandlerValidator{result: &url.Input{ID: &id}},
		&mockHandlerRepository{findResult: foundUrl},
	)

	w := performFindUrlRequest(handler, `{"id":"`+id+`"}`)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d, body=%s", http.StatusOK, w.Code, w.Body.String())
	}

	var got domain.Url
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to unmarshal response body: %v, body=%s", err, w.Body.String())
	}
	if got.LongUrl != foundUrl.LongUrl {
		t.Fatalf("expected LongUrl %q, got %q", foundUrl.LongUrl, got.LongUrl)
	}
}

func TestFindUrlHandler_ValidationError_ReturnsErrorStatusNotOK(t *testing.T) {
	validationErr := api_errors.NewValidationError([]api_errors.Fields{{Path: "id"}})

	handler := url_handler.NewFindUrlHandler(
		&mockFindHandlerValidator{err: validationErr},
		&mockHandlerRepository{},
	)

	w := performFindUrlRequest(handler, `{}`)

	if w.Code == http.StatusOK {
		t.Fatalf("expected an error status, got 200 OK, body=%s", w.Body.String())
	}
	if w.Code != validationErr.Status {
		t.Fatalf("expected status %d, got %d, body=%s", validationErr.Status, w.Code, w.Body.String())
	}
}

func TestFindUrlHandler_NotFound_ReturnsErrorStatusNotOK(t *testing.T) {
	id := "550e8400-e29b-41d4-a716-446655440000"
	notFoundErr := api_errors.NewNotFoundError(api_errors.URL)

	handler := url_handler.NewFindUrlHandler(
		&mockFindHandlerValidator{result: &url.Input{ID: &id}},
		&mockHandlerRepository{findErr: notFoundErr},
	)

	w := performFindUrlRequest(handler, `{"id":"`+id+`"}`)

	if w.Code == http.StatusOK {
		t.Fatalf("expected an error status, got 200 OK, body=%s", w.Body.String())
	}
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d, body=%s", http.StatusNotFound, w.Code, w.Body.String())
	}
}

func TestFindUrlHandler_InvalidJSONBody_ReturnsErrorStatusNotOK(t *testing.T) {
	handler := url_handler.NewFindUrlHandler(
		&mockFindHandlerValidator{result: &url.Input{}},
		&mockHandlerRepository{},
	)

	w := performFindUrlRequest(handler, `{"id":`)

	if w.Code == http.StatusOK {
		t.Fatalf("expected an error status, got 200 OK, body=%s", w.Body.String())
	}
}

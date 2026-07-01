package usecases_test

import (
	"testing"

	"gin-quickstart/src/application/usecases/url"
	"gin-quickstart/src/domain"
)

type mockCreateUrlUsecaseValidator struct {
	result *url.CreateUrlInput
	err    error
}

func (m *mockCreateUrlUsecaseValidator) Validate(input url.CreateUrlInput) (*url.CreateUrlInput, error) {
	return m.result, m.err
}

func TestCreateURLUsecase_SuccessCase(t *testing.T) {
	expectedUrl := &domain.Url{
		LongUrl:  "https://testing.com",
		ShortUrl: ptr("123"),
	}
	repo := &mockUrlRepository{result: expectedUrl}
	usecase := url.CreateUrlUsecase{
		Validator: &mockCreateUrlUsecaseValidator{
			result: &url.CreateUrlInput{LongUrl: "https://testing.com"},
		},
		UrlRepository: repo,
	}

	output, err := usecase.Execute(url.CreateUrlInput{LongUrl: "https://testing.com"})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if output != expectedUrl {
		t.Fatalf("expected %+v, got %+v", expectedUrl, output)
	}
}

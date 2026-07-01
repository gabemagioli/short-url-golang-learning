package usecases_test

import (
	stderrors "errors"
	"testing"

	"gin-quickstart/src/application/services/repositories"
	urluc "gin-quickstart/src/application/usecases/url"
	"gin-quickstart/src/domain"
)

type mockValidator struct {
	result *urluc.Input
	err    error
}

func (m *mockValidator) Validate(input urluc.Input) (*urluc.Input, error) {
	return m.result, m.err
}

type mockUrlRepository struct {
	result     *domain.Url
	err        error
	calledWith *repositories.FindByInput
}

func (m *mockUrlRepository) Create(params *domain.Url) (*domain.Url, error) { return m.result, m.err }
func (m *mockUrlRepository) Update(params *domain.Url)                      {}
func (m *mockUrlRepository) Delete(params *domain.Url)                      {}
func (m *mockUrlRepository) FindBy(params *repositories.FindByInput) (*domain.Url, error) {
	m.calledWith = params
	return m.result, m.err
}

func ptr(s string) *string { return &s }

func TestFindUrlUsecase_ValidationFails_ReturnsErrorWithoutCallingRepository(t *testing.T) {
	validationErr := stderrors.New("validation error")
	repo := &mockUrlRepository{}
	usecase := &urluc.FindUrlUsecase{
		Validator:     &mockValidator{err: validationErr},
		UrlRepository: repo,
	}

	_, err := usecase.Execute(urluc.Input{})

	if err == nil {
		t.Fatal("expected error when validation fails")
	}
	if err != validationErr {
		t.Fatalf("expected original validation error, got %v", err)
	}
	if repo.calledWith != nil {
		t.Fatal("repository should not be called when validation fails")
	}
}

func TestFindUrlUsecase_RepositoryFails_ReturnsError(t *testing.T) {
	repoErr := stderrors.New("repository error")
	usecase := &urluc.FindUrlUsecase{
		Validator: &mockValidator{
			result: &urluc.Input{
				ID:       ptr("some-id"),
				ShortUrl: ptr("http://short.com"),
				LongUrl:  ptr("http://long.com"),
			},
		},
		UrlRepository: &mockUrlRepository{err: repoErr},
	}

	_, err := usecase.Execute(urluc.Input{
		ID:       ptr("some-id"),
		ShortUrl: ptr("http://short.com"),
		LongUrl:  ptr("http://long.com"),
	})

	if err == nil {
		t.Fatal("expected error when repository fails")
	}
	if err != repoErr {
		t.Fatalf("expected repository error, got %v", err)
	}
}

func TestFindUrlUsecase_HappyPath_ReturnsFoundUrl(t *testing.T) {
	expectedUrl := &domain.Url{LongUrl: "http://long.com", ShortUrl: ptr("http://short.com")}
	repo := &mockUrlRepository{result: expectedUrl}
	usecase := &urluc.FindUrlUsecase{
		Validator: &mockValidator{
			result: &urluc.Input{
				ID:       ptr("some-id"),
				ShortUrl: ptr("http://short.com"),
				LongUrl:  ptr("http://long.com"),
			},
		},
		UrlRepository: repo,
	}

	result, err := usecase.Execute(urluc.Input{
		ID:       ptr("some-id"),
		ShortUrl: ptr("http://short.com"),
		LongUrl:  ptr("http://long.com"),
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result != expectedUrl {
		t.Fatalf("expected url %+v, got %+v", expectedUrl, result)
	}
}

func TestFindUrlUsecase_HappyPath_PassesValidatedFieldsToRepository(t *testing.T) {
	repo := &mockUrlRepository{result: &domain.Url{}}
	usecase := &urluc.FindUrlUsecase{
		Validator: &mockValidator{
			result: &urluc.Input{
				ID:       ptr("validated-id"),
				ShortUrl: ptr("http://validated-short.com"),
				LongUrl:  ptr("http://validated-long.com"),
			},
		},
		UrlRepository: repo,
	}

	usecase.Execute(urluc.Input{}) //nolint

	if repo.calledWith == nil {
		t.Fatal("expected repository to be called")
	}
	if repo.calledWith.ID != "validated-id" {
		t.Fatalf("expected ID 'validated-id', got '%s'", repo.calledWith.ID)
	}
	if repo.calledWith.ShortUrl != "http://validated-short.com" {
		t.Fatalf("expected ShortUrl 'http://validated-short.com', got '%s'", repo.calledWith.ShortUrl)
	}
	if repo.calledWith.LongUrl != "http://validated-long.com" {
		t.Fatalf("expected LongUrl 'http://validated-long.com', got '%s'", repo.calledWith.LongUrl)
	}
}

func TestFindUrlUsecase_NilFieldsAfterValidation_DoesNotPanic(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Execute panicked on nil pointer field: %v", r)
		}
	}()

	repo := &mockUrlRepository{result: &domain.Url{}}
	usecase := &urluc.FindUrlUsecase{
		Validator:     &mockValidator{result: &urluc.Input{ShortUrl: ptr("http://short.com")}},
		UrlRepository: repo,
	}

	usecase.Execute(urluc.Input{ShortUrl: ptr("http://short.com")})
}

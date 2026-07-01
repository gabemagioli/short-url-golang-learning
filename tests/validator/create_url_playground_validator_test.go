package validator_test

import (
	"testing"

	apperrors "gin-quickstart/src/application/errors"
	urluc "gin-quickstart/src/application/usecases/url"
	urlvalidator "gin-quickstart/src/infra/services/validator/url"
)

func TestValidate_FieldsNil_ReturnsError(t *testing.T) {
	v := &urlvalidator.CreateUrlValidator{}
	_, err := v.Validate(urluc.CreateUrlInput{})
	if err == nil {
		t.Fatal("expected error for empty input, got nil")
	}
}

func TestValidate_LongUrl_Passes(t *testing.T) {
	v := &urlvalidator.CreateUrlValidator{}
	_, err := v.Validate(urluc.CreateUrlInput{
		LongUrl: "https://url.com",
	})
	if err != nil {
		t.Fatalf("expected no error for valid UUID, got %v", err)
	}
}

func TestValidate_InvalidLongUrl_ReturnsValidationError(t *testing.T) {
	v := &urlvalidator.CreateUrlValidator{}
	_, err := v.Validate(urluc.CreateUrlInput{
		LongUrl: "Not-a-url",
	})
	if err == nil {
		t.Fatal("expected error for invalid URL, got nil")
	}
	valErr, ok := err.(*apperrors.ValidationError)
	if !ok {
		t.Fatalf("expected *errors.ValidationError, got %T", err)
	}
	if len(valErr.Fields) != 1 {
		t.Fatalf("expected 1 invalid field, got %d", len(valErr.Fields))
	}
	if valErr.Fields[0].Path != "longUrl" {
		t.Fatalf("expected field path 'longUrl', got '%s'", valErr.Fields[0].Path)
	}
}

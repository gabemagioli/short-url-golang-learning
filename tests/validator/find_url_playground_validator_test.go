package validator_test

import (
	"testing"

	apperrors "gin-quickstart/src/application/errors"
	urluc "gin-quickstart/src/application/usecases/url"
	urlvalidator "gin-quickstart/src/infra/services/validator/url"
)

func strPtr(s string) *string { return &s }

func TestValidate_AllFieldsNil_ReturnsError(t *testing.T) {
	v := &urlvalidator.FindUrlPlaygroundValidator{}
	_, err := v.Validate(urluc.Input{})
	if err == nil {
		t.Fatal("expected error for empty input, got nil")
	}
}

func TestValidate_ValidUUID_Passes(t *testing.T) {
	v := &urlvalidator.FindUrlPlaygroundValidator{}
	_, err := v.Validate(urluc.Input{
		ID: strPtr("550e8400-e29b-41d4-a716-446655440000"),
	})
	if err != nil {
		t.Fatalf("expected no error for valid UUID, got %v", err)
	}
}

func TestValidate_ValidLongUrl_Passes(t *testing.T) {
	v := &urlvalidator.FindUrlPlaygroundValidator{}
	_, err := v.Validate(urluc.Input{
		LongUrl: strPtr("https://www.example.com/path"),
	})
	if err != nil {
		t.Fatalf("expected no error for valid URL, got %v", err)
	}
}

func TestValidate_InvalidUUID_ReturnsValidationError(t *testing.T) {
	v := &urlvalidator.FindUrlPlaygroundValidator{}
	_, err := v.Validate(urluc.Input{
		ID: strPtr("not-a-uuid"),
	})
	if err == nil {
		t.Fatal("expected error for invalid UUID, got nil")
	}
	valErr, ok := err.(*apperrors.ValidationError)
	if !ok {
		t.Fatalf("expected *errors.ValidationError, got %T", err)
	}
	if len(valErr.Fields) != 1 {
		t.Fatalf("expected 1 invalid field, got %d", len(valErr.Fields))
	}
	if valErr.Fields[0].Path != "id" {
		t.Fatalf("expected field path 'id', got '%s'", valErr.Fields[0].Path)
	}
}

func TestValidate_InvalidUrl_ReturnsValidationError(t *testing.T) {
	v := &urlvalidator.FindUrlPlaygroundValidator{}
	_, err := v.Validate(urluc.Input{
		LongUrl: strPtr("not-a-url"),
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

// Valid non-nil fields must not appear in the error — only the field that actually failed.
func TestValidate_ValidIDAndInvalidLongUrl_OnlyReportsLongUrl(t *testing.T) {
	v := &urlvalidator.FindUrlPlaygroundValidator{}
	_, err := v.Validate(urluc.Input{
		ID:      strPtr("550e8400-e29b-41d4-a716-446655440000"),
		LongUrl: strPtr("not-a-url"),
	})
	if err == nil {
		t.Fatal("expected error for invalid LongUrl, got nil")
	}
	valErr, ok := err.(*apperrors.ValidationError)
	if !ok {
		t.Fatalf("expected *errors.ValidationError, got %T", err)
	}
	if len(valErr.Fields) != 1 {
		t.Fatalf("expected exactly 1 invalid field (longUrl), got %d: %v", len(valErr.Fields), valErr.Fields)
	}
	if valErr.Fields[0].Path != "longUrl" {
		t.Fatalf("expected field path 'longUrl', got '%s'", valErr.Fields[0].Path)
	}
}

// All three fields invalid → all three must be reported.
func TestValidate_MultipleInvalidFields_ReportsAll(t *testing.T) {
	v := &urlvalidator.FindUrlPlaygroundValidator{}
	_, err := v.Validate(urluc.Input{
		ID:       strPtr("not-a-uuid"),
		LongUrl:  strPtr("not-a-url"),
		ShortUrl: strPtr("also-not-a-url"),
	})
	if err == nil {
		t.Fatal("expected error for multiple invalid fields, got nil")
	}
	valErr, ok := err.(*apperrors.ValidationError)
	if !ok {
		t.Fatalf("expected *errors.ValidationError, got %T", err)
	}
	if len(valErr.Fields) != 3 {
		t.Fatalf("expected 3 invalid fields, got %d", len(valErr.Fields))
	}
}

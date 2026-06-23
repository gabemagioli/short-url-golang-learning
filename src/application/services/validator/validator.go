package validator

type Validator interface {
	Validate(input any) any
}

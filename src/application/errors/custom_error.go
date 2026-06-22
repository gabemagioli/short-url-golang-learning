package errors

import "fmt"

type CustomError struct {
	Status  int
	Name    string
	Message string
	Fields  any
}

func (e CustomError) Error() string {
	return fmt.Sprintf("Error %s", e.Message)
}

func NewCustomError() error {
	return CustomError{
		Status:  400,
		Message: "Custom Error",
		Name:    "CustomError",
		Fields:  nil,
	}
}

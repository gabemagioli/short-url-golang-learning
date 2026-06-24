package errors

import "fmt"

type CustomError struct {
	Status  int
	Name    string
	Message string
}

func (e CustomError) Error() string {
	return fmt.Sprintf("Error %s", e.Name)
}

func NewCustomError() error {
	return CustomError{
		Status:  400,
		Name:    "CustomError",
		Message: "Custom API Error",
	}
}

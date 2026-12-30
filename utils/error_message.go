package utils

import (
	"errors"
	"fmt"

	"github.com/go-playground/validator/v10"
)

func RequiredMessage(entityName, coloumn string) error {
	return fmt.Errorf("Please input %s for entity %s", coloumn, entityName)
}

func EnumMessage(entityName, coloumn string) error {
	return fmt.Errorf("Input value for %s for entity %s doesn't match", coloumn, entityName)
}

func ErrorInputvalidation(err error) map[string]string {
	var validationErrors validator.ValidationErrors
	if errors.As(err, &validationErrors) {
		fieldErrors := make(map[string]string, len(validationErrors))
		for _, fe := range validationErrors {
			fieldErrors[fe.Field()] = FormatValidationError(fe)
		}
		return fieldErrors
	}

	return nil
}

func FormatValidationError(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "is required"
	case "email":
		return "must be a valid email address"
	case "min":
		return fmt.Sprintf("must be at least %s characters", fe.Param())
	case "max":
		return fmt.Sprintf("must be at most %s characters", fe.Param())
	default:
		return fmt.Sprintf("failed on the '%s' tag", fe.Tag())
	}
}

package validation

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

type ValidationError struct {
	MemberName   string `json:"memberName"`
	ErrorMessage string `json:"errorMessage"`
}

type ValidationResult struct {
	Errors []ValidationError
}

func (v *ValidationResult) IsValid() bool {
	return len(v.Errors) == 0
}

func (v *ValidationResult) AddError(memberName, message string) {
	v.Errors = append(v.Errors, ValidationError{
		MemberName:   memberName,
		ErrorMessage: message,
	})
}

func (v *ValidationResult) ToError() error {
	if v.IsValid() {
		return nil
	}
	var msgs []string
	for _, e := range v.Errors {
		msgs = append(msgs, fmt.Sprintf("%s: %s", e.MemberName, e.ErrorMessage))
	}
	return fmt.Errorf("validation failed: %s", strings.Join(msgs, "; "))
}

type IValidator interface {
	Validate(obj any) (*ValidationResult, error)
}

type StructValidator struct {
	validate *validator.Validate
}

func NewStructValidator() *StructValidator {
	return &StructValidator{
		validate: validator.New(),
	}
}

func (v *StructValidator) Validate(obj any) (*ValidationResult, error) {
	result := &ValidationResult{}
	if obj == nil {
		return result, nil
	}

	if kind := reflect.ValueOf(obj).Kind(); kind == reflect.Ptr {
		obj = reflect.ValueOf(obj).Elem().Interface()
	}

	err := v.validate.Struct(obj)
	if err == nil {
		return result, nil
	}

	validationErrors, ok := err.(validator.ValidationErrors)
	if !ok {
		return result, err
	}

	for _, e := range validationErrors {
		field := e.Field()
		msg := v.getErrorMessage(e)
		result.AddError(field, msg)
	}

	return result, nil
}

func (v *StructValidator) getErrorMessage(e validator.FieldError) string {
	switch e.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", e.Field())
	case "min":
		return fmt.Sprintf("%s must be at least %s characters", e.Field(), e.Param())
	case "max":
		return fmt.Sprintf("%s must be at most %s characters", e.Field(), e.Param())
	case "email":
		return fmt.Sprintf("%s must be a valid email address", e.Field())
	case "eq":
		return fmt.Sprintf("%s must be equal to %s", e.Field(), e.Param())
	case "ne":
		return fmt.Sprintf("%s must not be equal to %s", e.Field(), e.Param())
	case "gt":
		return fmt.Sprintf("%s must be greater than %s", e.Field(), e.Param())
	case "gte":
		return fmt.Sprintf("%s must be greater than or equal to %s", e.Field(), e.Param())
	case "lt":
		return fmt.Sprintf("%s must be less than %s", e.Field(), e.Param())
	case "lte":
		return fmt.Sprintf("%s must be less than or equal to %s", e.Field(), e.Param())
	case "uuid":
		return fmt.Sprintf("%s must be a valid UUID", e.Field())
	default:
		return fmt.Sprintf("%s failed validation: %s", e.Field(), e.Tag())
	}
}

func ValidateStruct(obj any) (*ValidationResult, error) {
	v := NewStructValidator()
	return v.Validate(obj)
}

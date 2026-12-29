package resolver

import (
	"fmt"
	"reflect"

	"github.com/go-playground/validator/v10"
	"github.com/james5635/coffee/backend/service"
)

var validate = validator.New(validator.WithRequiredStructEnabled())

// validateInput validates GraphQL argument structs using the validate tags
// generated from @goTag directives (and explicit argument tags). Nested structs
// and slices of input objects are validated recursively. Failures surface as
// BAD_USER_INPUT via service.ErrInvalidInput.
func validateInput(input any) error {
	value := reflect.ValueOf(input)
	for value.IsValid() && (value.Kind() == reflect.Pointer || value.Kind() == reflect.Slice || value.Kind() == reflect.Array) {
		switch value.Kind() {
		case reflect.Pointer:
			if value.IsNil() {
				return nil
			}
			value = value.Elem()
		case reflect.Slice, reflect.Array:
			for i := 0; i < value.Len(); i++ {
				if err := validateInput(value.Index(i).Interface()); err != nil {
					return err
				}
			}
			return nil
		}
	}
	if !value.IsValid() || value.Kind() != reflect.Struct {
		return nil
	}
	if err := validate.Struct(value.Interface()); err != nil {
		return fmt.Errorf("%w: %v", service.ErrInvalidInput, err)
	}
	return nil
}

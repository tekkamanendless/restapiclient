package restapiclient

import "reflect"

// ValidateRequestInput validates that the given type can be used with [Client.DoFull].
//
// If there are any issues with the type or its tags, then an error will be returned.
func ValidateRequestInput[T any]() error {
	valueType := reflect.TypeFor[T]()
	value := reflect.New(valueType)
	_, err := ParseRequestInput(value.Interface())
	if err != nil {
		return err
	}
	return nil
}

// MustValidateRequestInput will panic if the type cannot be used with [Client.DoFull].
//
// This will always return true (or it will panic).  The return type is only present so
// that you can force validation at compile time via:
//
//	var _ = MustValidateRequestInput[MyType]()
func MustValidateRequestInput[T any]() bool {
	if err := ValidateRequestInput[T](); err != nil {
		panic(err)
	}
	return true
}

package reflecthelper

import (
	"fmt"
	"reflect"
	"strconv"
)

// ReflectValueToString converts a value, represented by a reflect.Value, to a string.
//
// If the value implements the fmt.Stringer interface, then the String method is called and the result is returned.
//
// Otherwise, if the value has an underlying base type, then that type is converted to a string.
//
// If it cannot be converted to a string, then an error is returned.
func ReflectValueToString(value reflect.Value) (string, error) {
	if !value.IsValid() {
		return "", fmt.Errorf("value is not valid")
	}

	if value.Kind() == reflect.Pointer && (value.IsNil() || value.IsZero()) {
		return "", fmt.Errorf("value is nil")
	}

	if value.CanInterface() {
		switch v := value.Interface().(type) {
		case fmt.Stringer:
			return v.String(), nil
		}
	}

	if value.Kind() == reflect.Pointer {
		if !value.IsNil() {
			return ReflectValueToString(value.Elem())
		}
	} else if value.Kind() == reflect.Interface {
		return ReflectValueToString(value.Elem())
	}

	switch value.Kind() {
	case reflect.String:
		return value.String(), nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(value.Int(), 10), nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return strconv.FormatUint(value.Uint(), 10), nil
	case reflect.Float32:
		return strconv.FormatFloat(value.Float(), 'f', -1, 32), nil
	case reflect.Float64:
		return strconv.FormatFloat(value.Float(), 'f', -1, 64), nil
	case reflect.Bool:
		return strconv.FormatBool(value.Bool()), nil
	}

	return "", fmt.Errorf("unsupported value kind=%s type=%s", value.Kind(), value.Type())
}

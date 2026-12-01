package reflecthelper

import (
	"fmt"
	"reflect"
	"strconv"
)

func ReflectValueToString(value reflect.Value) (string, error) {
	if value.Kind() == reflect.String {
		return value.String(), nil
	} else if v, ok := reflect.TypeAssert[string](value); ok {
		return v, nil
	} else if v, ok := reflect.TypeAssert[int](value); ok {
		return strconv.Itoa(v), nil
	} else if v, ok := reflect.TypeAssert[int64](value); ok {
		return strconv.FormatInt(v, 10), nil
	} else if v, ok := reflect.TypeAssert[float64](value); ok {
		return strconv.FormatFloat(v, 'f', -1, 64), nil
	} else if v, ok := reflect.TypeAssert[bool](value); ok {
		return strconv.FormatBool(v), nil
	} else if v, ok := reflect.TypeAssert[fmt.Stringer](value); ok {
		return v.String(), nil
	}

	return "", fmt.Errorf("unsupported value type: %s", value.Type())
}

func ReflectListAllBlankStructFields(value reflect.Value) []reflect.StructField {
	for value.Kind() == reflect.Ptr {
		value = value.Elem()
	}
	if value.Kind() != reflect.Struct {
		return nil
	}

	var blankStructFields []reflect.StructField
	for i := range value.Type().NumField() {
		structField := value.Type().Field(i)
		if structField.Name == "_" {
			blankStructFields = append(blankStructFields, structField)
			continue
		}

		if structField.Anonymous {
			blankStructFields = append(blankStructFields, ReflectListAllBlankStructFields(value.FieldByName(structField.Name))...)
			continue
		}
	}

	return blankStructFields
}

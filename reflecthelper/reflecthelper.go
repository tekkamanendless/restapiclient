package reflecthelper

import (
	"fmt"
	"reflect"
	"strconv"
)

func ReflectValueToString(value reflect.Value) (string, error) {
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
	case reflect.Float32, reflect.Float64:
		return strconv.FormatFloat(value.Float(), 'f', -1, 64), nil
	case reflect.Bool:
		return strconv.FormatBool(value.Bool()), nil
	}

	return "", fmt.Errorf("unsupported value kind=%s type=%s", value.Kind(), value.Type())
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

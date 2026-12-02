package reflecthelper

import "reflect"

// ReflectListAllBlankStructFields lists all blank struct fields of a value, represented by a reflect.Value.
//
// This will list all blank struct fields ("_"), recursively checking anonymous fields.
func ReflectListAllBlankStructFields(value reflect.Value) []reflect.StructField {
	for value.Kind() == reflect.Pointer {
		value = value.Elem()
	}
	if value.Kind() != reflect.Struct {
		return nil
	}

	blankStructFields := []reflect.StructField{}
	for structField := range value.Type().Fields() {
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

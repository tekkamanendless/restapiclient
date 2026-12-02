package reflecthelper

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestReflectListAllBlankStructFields(t *testing.T) {
	type TestType struct{}
	packagePath := reflect.TypeOf(TestType{}).PkgPath()

	type EmbeddedStruct1 struct {
		_ string `test:"1"`
		_ string `test:"2"`
	}
	type EmbeddedStruct2 struct {
		_ string `test:"3"`
		_ string `test:"4"`
	}

	rows := []struct {
		description string
		input       any
		output      []reflect.StructField
	}{
		{
			description: "nil",
			input:       nil,
			output:      nil,
		},
		{
			description: "string",
			input:       "test",
			output:      nil,
		},
		{
			description: "string pointer",
			input:       new(string("test")),
			output:      nil,
		},
		{
			description: "empty struct",
			input:       struct{}{},
			output:      []reflect.StructField{},
		},
		{
			description: "struct with visible fields",
			input: struct {
				FirstName string
				LastName  string
			}{},
			output: []reflect.StructField{},
		},
		{
			description: "struct with blank field",
			input: struct {
				_ string
			}{},
			output: []reflect.StructField{
				{Name: "_", PkgPath: packagePath, Type: reflect.TypeFor[string](), Offset: 0, Index: []int{0}},
			},
		},
		{
			description: "struct with blank field",
			input: struct {
				_ string `test:"1"`
			}{},
			output: []reflect.StructField{
				{Name: "_", PkgPath: packagePath, Tag: reflect.StructTag(`test:"1"`), Type: reflect.TypeFor[string](), Offset: 0, Index: []int{0}},
			},
		},
		{
			description: "struct with blank fields in order",
			input: struct {
				_ string `test:"1"`
				_ string `test:"2"`
			}{},
			output: []reflect.StructField{
				{Name: "_", PkgPath: packagePath, Tag: reflect.StructTag(`test:"1"`), Type: reflect.TypeFor[string](), Offset: 0, Index: []int{0}},
				{Name: "_", PkgPath: packagePath, Tag: reflect.StructTag(`test:"2"`), Type: reflect.TypeFor[string](), Offset: 0 + reflect.TypeFor[string]().Size(), Index: []int{1}},
			},
		},
		{
			description: "embedded struct in order",
			input: struct {
				EmbeddedStruct1
			}{},
			output: []reflect.StructField{
				{Name: "_", PkgPath: packagePath, Tag: reflect.StructTag(`test:"1"`), Type: reflect.TypeFor[string](), Offset: 0, Index: []int{0}},
				{Name: "_", PkgPath: packagePath, Tag: reflect.StructTag(`test:"2"`), Type: reflect.TypeFor[string](), Offset: 0 + reflect.TypeFor[string]().Size(), Index: []int{1}},
			},
		},
		{
			description: "embedded struct in order",
			input: struct {
				EmbeddedStruct1
				EmbeddedStruct2
			}{},
			output: []reflect.StructField{
				{Name: "_", PkgPath: packagePath, Tag: reflect.StructTag(`test:"1"`), Type: reflect.TypeFor[string](), Offset: 0, Index: []int{0}},
				{Name: "_", PkgPath: packagePath, Tag: reflect.StructTag(`test:"2"`), Type: reflect.TypeFor[string](), Offset: 0 + reflect.TypeFor[string]().Size(), Index: []int{1}},
				{Name: "_", PkgPath: packagePath, Tag: reflect.StructTag(`test:"3"`), Type: reflect.TypeFor[string](), Offset: 0, Index: []int{0}},
				{Name: "_", PkgPath: packagePath, Tag: reflect.StructTag(`test:"4"`), Type: reflect.TypeFor[string](), Offset: 0 + reflect.TypeFor[string]().Size(), Index: []int{1}},
			},
		},
		{
			description: "embedded struct with duplicated field",
			input: struct {
				EmbeddedStruct1
				_ string `test:"1"`
			}{},
			output: []reflect.StructField{
				{Name: "_", PkgPath: packagePath, Tag: reflect.StructTag(`test:"1"`), Type: reflect.TypeFor[string](), Offset: 0, Index: []int{0}},
				{Name: "_", PkgPath: packagePath, Tag: reflect.StructTag(`test:"2"`), Type: reflect.TypeFor[string](), Offset: 0 + reflect.TypeFor[string]().Size(), Index: []int{1}},
				{Name: "_", PkgPath: packagePath, Tag: reflect.StructTag(`test:"1"`), Type: reflect.TypeFor[string](), Offset: 0 + 2*reflect.TypeFor[string]().Size(), Index: []int{1}},
			},
		},
	}
	for rowIndex, row := range rows {
		t.Run(fmt.Sprintf("%d/%s", rowIndex, row.description), func(t *testing.T) {
			output := ReflectListAllBlankStructFields(reflect.ValueOf(row.input))
			require.Equal(t, row.output, output)
		})
	}
}

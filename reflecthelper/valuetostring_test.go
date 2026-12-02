package reflecthelper

import (
	"fmt"
	"reflect"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

type MyString string

type ReverseString string

var _ fmt.Stringer = (ReverseString)("")

func (r ReverseString) String() string {
	runes := []rune(r)
	slices.Reverse(runes)
	return string(runes)
}

func TestReflectValueToString(t *testing.T) {
	rows := []struct {
		description string
		input       any
		output      string
		success     bool
	}{
		{
			description: "string",
			input:       "test",
			output:      "test",
			success:     true,
		},
		{
			description: "string",
			input:       "123",
			output:      "123",
			success:     true,
		},
		{
			description: "string",
			input:       "123.456",
			output:      "123.456",
			success:     true,
		},
		{
			description: "string pointer",
			input:       new(string("test")),
			output:      "test",
			success:     true,
		},
		{
			description: "bool",
			input:       true,
			output:      "true",
			success:     true,
		},
		{
			description: "bool",
			input:       false,
			output:      "false",
			success:     true,
		},
		{
			description: "bool pointer",
			input:       new(bool(true)),
			output:      "true",
			success:     true,
		},
		{
			description: "nil bool pointer",
			input:       (*bool)(nil),
			success:     false,
		},
		{
			description: "nil",
			input:       nil,
			success:     false,
		},
		{
			description: "nil int pointer",
			input:       (*int)(nil),
			success:     false,
		},
		{
			description: "int pointer",
			input:       new(int(123)),
			output:      "123",
			success:     true,
		},
		{
			description: "int",
			input:       int(123),
			output:      "123",
			success:     true,
		},
		{
			description: "int8",
			input:       int8(123),
			output:      "123",
			success:     true,
		},
		{
			description: "int16",
			input:       int16(123),
			output:      "123",
			success:     true,
		},
		{
			description: "int32",
			input:       int32(123),
			output:      "123",
			success:     true,
		},
		{
			description: "int64",
			input:       int64(123),
			output:      "123",
			success:     true,
		},
		{
			description: "uint",
			input:       uint(123),
			output:      "123",
			success:     true,
		},
		{
			description: "uint8",
			input:       uint8(123),
			output:      "123",
			success:     true,
		},
		{
			description: "uint16",
			input:       uint16(123),
			output:      "123",
			success:     true,
		},
		{
			description: "uint32",
			input:       uint32(123),
			output:      "123",
			success:     true,
		},
		{
			description: "uint64",
			input:       uint64(123),
			output:      "123",
			success:     true,
		},
		{
			description: "float32",
			input:       float32(123.456),
			output:      "123.456",
			success:     true,
		},
		{
			description: "float32",
			input:       float32(-123.456),
			output:      "-123.456",
			success:     true,
		},
		{
			description: "float64",
			input:       float64(123.456),
			output:      "123.456",
			success:     true,
		},
		{
			description: "float64",
			input:       float64(-123.456),
			output:      "-123.456",
			success:     true,
		},
		{
			description: "[]string",
			input:       []string{"test", "test2"},
			success:     false,
		},
		{
			description: "[]int",
			input:       []int{123, 456},
			success:     false,
		},
		{
			description: "[]float64",
			input:       []float64{123.456, 789.012},
			success:     false,
		},
		{
			description: "Custom struct",
			input: struct {
				Name string
			}{
				Name: "test",
			},
			success: false,
		},
		{
			description: "Base type is string",
			input:       MyString("test"),
			output:      "test",
			success:     true,
		},
		{
			description: "Stringer",
			input:       ReverseString("test"),
			output:      "tset",
			success:     true,
		},
		{
			description: "nil interface",
			input:       (fmt.Stringer)(nil),
			success:     false,
		},
		{
			description: "nil interface pointer",
			input:       (*fmt.Stringer)(nil),
			success:     false,
		},
		{
			description: "Stringer interface",
			input:       (fmt.Stringer)(ReverseString("test")),
			output:      "tset",
			success:     true,
		},
		{
			description: "Stringer interface via pointer",
			input:       (fmt.Stringer)(new(ReverseString("test"))),
			output:      "tset",
			success:     true,
		},
		{
			description: "Stringer interface pointer",
			input:       func() any { s := (fmt.Stringer)(ReverseString("test")); return &s }(),
			output:      "tset",
			success:     true,
		},
		{
			description: "error interface",
			input:       fmt.Errorf("test"),
			success:     false, // error does not have a String method.
		},
		{
			description: "error interface pointer",
			input:       func() any { err := fmt.Errorf("test"); return &err }(),
			success:     false, // error does not have a String method.
		},
		{
			description: "function",
			input:       func() string { return "test" },
			success:     false,
		},
	}
	for rowIndex, row := range rows {
		t.Run(fmt.Sprintf("%d/%s", rowIndex, row.description), func(t *testing.T) {
			output, err := ReflectValueToString(reflect.ValueOf(row.input))
			if !row.success {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, row.output, output)
		})
	}
}

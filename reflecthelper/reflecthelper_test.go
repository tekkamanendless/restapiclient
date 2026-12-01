package reflecthelper

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestReflectValueToString(t *testing.T) {
	rows := []struct {
		description string
		input       any
		output      string
		success     bool
	}{
		{
			description: "String",
			input:       "test",
			output:      "test",
			success:     true,
		},
		{
			description: "String",
			input:       "123",
			output:      "123",
			success:     true,
		},
		{
			description: "String",
			input:       "123.456",
			output:      "123.456",
			success:     true,
		},
		{
			description: "Boolean",
			input:       true,
			output:      "true",
			success:     true,
		},
		{
			description: "Boolean",
			input:       false,
			output:      "false",
			success:     true,
		},
		{
			description: "Slice of strings",
			input:       []string{"test", "test2"},
			success:     false,
		},
		{
			description: "Slice of ints",
			input:       []int{123, 456},
			success:     false,
		},
		{
			description: "Slice of floats",
			input:       []float64{123.456, 789.012},
			success:     false,
		},
		{
			description: "Custom",
			input: struct {
				Name string
			}{
				Name: "test",
			},
			success: false,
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

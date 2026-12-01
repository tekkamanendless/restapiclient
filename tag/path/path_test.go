package path

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseTag(t *testing.T) {
	rows := []struct {
		description string
		input       string
		output      Tag
		success     bool
	}{
		{
			description: "Empty tag",
			input:       "",
			success:     false,
		},
		{
			description: "Tag with name",
			input:       "variable1",
			output: Tag{
				Name: "variable1",
			},
			success: true,
		},
		{
			description: "Tag with name and value",
			input:       "variable1:value1",
			output: Tag{
				Name:  "variable1",
				Value: new("value1"),
			},
			success: true,
		},
		{
			description: "Tag with name and extra",
			input:       "variable1,extra1",
			success:     false,
		},
		{
			description: "Tag with name and value and extra",
			input:       "variable1:value1,extra1",
			success:     false,
		},
	}
	for rowIndex, row := range rows {
		t.Run(fmt.Sprintf("%d/%s", rowIndex, row.description), func(t *testing.T) {
			output, err := ParseTag(row.input)
			if !row.success {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, row.output, output)
		})
	}
}

func TestApplyTag(t *testing.T) {
	rows := []struct {
		description string
		input       Tag
		value       reflect.Value
		output      map[string]string
		success     bool
	}{
		{
			description: "Fixed value",
			input: Tag{
				Name:  "variable1",
				Value: new("value1"),
			},
			output: map[string]string{
				"variable1": "value1",
			},
			success: true,
		},
		{
			description: "String value",
			input: Tag{
				Name: "variable1",
			},
			value: reflect.ValueOf("value1"),
			output: map[string]string{
				"variable1": "value1",
			},
			success: true,
		},
		{
			description: "Integer value",
			input: Tag{
				Name: "variable1",
			},
			value: reflect.ValueOf(int(123)),
			output: map[string]string{
				"variable1": "123",
			},
			success: true,
		},
		{
			description: "Float value",
			input: Tag{
				Name: "variable1",
			},
			value: reflect.ValueOf(float64(123)),
			output: map[string]string{
				"variable1": "123",
			},
			success: true,
		},
		{
			description: "Float value",
			input: Tag{
				Name: "variable1",
			},
			value: reflect.ValueOf(float64(123.456)),
			output: map[string]string{
				"variable1": "123.456",
			},
			success: true,
		},
		{
			description: "Boolean value",
			input: Tag{
				Name: "variable1",
			},
			value: reflect.ValueOf(true),
			output: map[string]string{
				"variable1": "true",
			},
			success: true,
		},
		{
			description: "Bad value",
			input: Tag{
				Name: "variable1",
			},
			value:   reflect.ValueOf(func() {}),
			success: false,
		},
	}
	for rowIndex, row := range rows {
		t.Run(fmt.Sprintf("%d/%s", rowIndex, row.description), func(t *testing.T) {
			output := map[string]string{}
			err := ApplyTag(row.input, row.value, output)
			if !row.success {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, row.output, output)
		})
	}
}

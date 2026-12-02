package header

import (
	"fmt"
	"net/http"
	"reflect"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type JustDate time.Time

var _ fmt.Stringer = (*JustDate)(nil)

func (j JustDate) String() string {
	return time.Time(j).Format("2006-01-02")
}

type JustTime time.Time

var _ fmt.Stringer = (*JustTime)(nil)

func (j JustTime) String() string {
	return time.Time(j).Format("15:04:05")
}

type SpecialArray []string

var _ HeaderEncoder = (SpecialArray)(nil)

func (s SpecialArray) EncodeHeaders(key string, v *http.Header) error {
	for i, item := range s {
		v.Set(fmt.Sprintf("%s-%d", key, i), item)
	}
	return nil
}

type FailEncoder string

var _ HeaderEncoder = (FailEncoder)("")

func (f FailEncoder) EncodeHeaders(key string, v *http.Header) error {
	return fmt.Errorf("error encoding headers")
}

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
			description: "Tag with name and omitempty",
			input:       "variable1,omitempty",
			output: Tag{
				Name:      "variable1",
				OmitEmpty: true,
			},
			success: true,
		},
		{
			description: "Tag with name and value and omitempty",
			input:       "variable1:value1,omitempty",
			output: Tag{
				Name:      "variable1",
				Value:     new("value1"),
				OmitEmpty: true,
			},
			success: true,
		},
		{
			description: "Tag with name and value and omitempty and comma",
			input:       "variable1:value1,omitempty,comma",
			output: Tag{
				Name:           "variable1",
				Value:          new("value1"),
				OmitEmpty:      true,
				CommaSeparated: true,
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
		{
			description: "Tag with name and value and empty extra",
			input:       "variable1:value1,,",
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
		output      http.Header
		success     bool
	}{
		{
			description: "Skipped tag",
			input: Tag{
				Name: "-",
			},
			value:   reflect.ValueOf("value1"),
			output:  http.Header{},
			success: true,
		},
		{
			description: "Fixed value",
			input: Tag{
				Name:  "variable1",
				Value: new("value1"),
			},
			output: http.Header{
				"Variable1": {"value1"},
			},
			success: true,
		},
		{
			description: "Fixed value with omitempty",
			input: Tag{
				Name:      "variable1",
				Value:     new(""),
				OmitEmpty: true,
			},
			output:  http.Header{},
			success: true,
		},
		{
			description: "String value",
			input: Tag{
				Name: "variable1",
			},
			value: reflect.ValueOf("value1"),
			output: http.Header{
				"Variable1": {"value1"},
			},
			success: true,
		},
		{
			description: "Omit empty value",
			input: Tag{
				Name:      "variable1",
				OmitEmpty: true,
			},
			value:   reflect.ValueOf(""),
			output:  http.Header{},
			success: true,
		},
		{
			description: "Integer value",
			input: Tag{
				Name: "variable1",
			},
			value: reflect.ValueOf(int(123)),
			output: http.Header{
				"Variable1": {"123"},
			},
			success: true,
		},
		{
			description: "Float value",
			input: Tag{
				Name: "variable1",
			},
			value: reflect.ValueOf(float64(123)),
			output: http.Header{
				"Variable1": {"123"},
			},
			success: true,
		},
		{
			description: "Float value",
			input: Tag{
				Name: "variable1",
			},
			value: reflect.ValueOf(float64(123.456)),
			output: http.Header{
				"Variable1": {"123.456"},
			},
			success: true,
		},
		{
			description: "Boolean value",
			input: Tag{
				Name: "variable1",
			},
			value: reflect.ValueOf(true),
			output: http.Header{
				"Variable1": {"true"},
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
		{
			description: "Slice value",
			input: Tag{
				Name: "variable1",
			},
			value: reflect.ValueOf([]string{"value1", "value2"}),
			output: http.Header{
				"Variable1": {"value1", "value2"},
			},
			success: true,
		},
		{
			description: "Slice value",
			input: Tag{
				Name:           "variable1",
				CommaSeparated: true,
			},
			value: reflect.ValueOf([]string{"value1", "value2"}),
			output: http.Header{
				"Variable1": {"value1,value2"},
			},
			success: true,
		},
		{
			description: "Mixed slice value",
			input: Tag{
				Name: "variable1",
			},
			value: reflect.ValueOf([]any{"value1", 123, JustDate(time.Date(2026, time.January, 1, 12, 30, 0, 0, time.UTC)), JustTime(time.Date(2026, time.January, 1, 12, 30, 0, 0, time.UTC))}),
			output: http.Header{
				"Variable1": {"value1", "123", "2026-01-01", "12:30:00"},
			},
			success: true,
		},
		{
			description: "Mixed slice value",
			input: Tag{
				Name:           "variable1",
				CommaSeparated: true,
			},
			value: reflect.ValueOf([]any{"value1", 123, JustDate(time.Date(2026, time.January, 1, 12, 30, 0, 0, time.UTC)), JustTime(time.Date(2026, time.January, 1, 12, 30, 0, 0, time.UTC))}),
			output: http.Header{
				"Variable1": {"value1,123,2026-01-01,12:30:00"},
			},
			success: true,
		},
		{
			description: "Special encoder value",
			input: Tag{
				Name: "variable1",
			},
			value: reflect.ValueOf(SpecialArray{"value1", "value2"}),
			output: http.Header{
				"Variable1-0": {"value1"},
				"Variable1-1": {"value2"},
			},
			success: true,
		},
		{
			description: "Special encoder value in a slice",
			input: Tag{
				Name: "variable1",
			},
			value:   reflect.ValueOf([]any{"value1", SpecialArray{"value1", "value2"}}),
			success: false,
		},
		{
			description: "Fail encoder value",
			input: Tag{
				Name: "variable1",
			},
			value:   reflect.ValueOf(FailEncoder("value1")),
			success: false,
		},
	}
	for rowIndex, row := range rows {
		t.Run(fmt.Sprintf("%d/%s", rowIndex, row.description), func(t *testing.T) {
			output := http.Header{}
			err := ApplyTag(row.input, row.value, &output)
			if !row.success {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, row.output, output)
		})
	}
}

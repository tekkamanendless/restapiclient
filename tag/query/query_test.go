package query

import (
	"fmt"
	"net/url"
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

var _ QueryEncoder = (SpecialArray)(nil)

func (s SpecialArray) EncodeValues(key string, v *url.Values) error {
	for i, item := range s {
		v.Set(fmt.Sprintf("%s[%d]", key, i), item)
	}
	return nil
}

type FailEncoder string

var _ QueryEncoder = (FailEncoder)("")

func (f FailEncoder) EncodeValues(key string, v *url.Values) error {
	return fmt.Errorf("error encoding values")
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
		output      url.Values
		success     bool
	}{
		{
			description: "Skipped tag",
			input: Tag{
				Name: "-",
			},
			value:   reflect.ValueOf("value1"),
			output:  url.Values{},
			success: true,
		},
		{
			description: "Fixed value",
			input: Tag{
				Name:  "variable1",
				Value: new("value1"),
			},
			output: url.Values{
				"variable1": {"value1"},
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
			output:  url.Values{},
			success: true,
		},
		{
			description: "String value",
			input: Tag{
				Name: "variable1",
			},
			value: reflect.ValueOf("value1"),
			output: url.Values{
				"variable1": {"value1"},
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
			output:  url.Values{},
			success: true,
		},
		{
			description: "Integer value",
			input: Tag{
				Name: "variable1",
			},
			value: reflect.ValueOf(int(123)),
			output: url.Values{
				"variable1": {"123"},
			},
			success: true,
		},
		{
			description: "Float value",
			input: Tag{
				Name: "variable1",
			},
			value: reflect.ValueOf(float64(123)),
			output: url.Values{
				"variable1": {"123"},
			},
			success: true,
		},
		{
			description: "Float value",
			input: Tag{
				Name: "variable1",
			},
			value: reflect.ValueOf(float64(123.456)),
			output: url.Values{
				"variable1": {"123.456"},
			},
			success: true,
		},
		{
			description: "Boolean value",
			input: Tag{
				Name: "variable1",
			},
			value: reflect.ValueOf(true),
			output: url.Values{
				"variable1": {"true"},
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
			output: url.Values{
				"variable1": {"value1", "value2"},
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
			output: url.Values{
				"variable1": {"value1,value2"},
			},
			success: true,
		},
		{
			description: "Mixed slice value",
			input: Tag{
				Name: "variable1",
			},
			value: reflect.ValueOf([]any{"value1", 123, JustDate(time.Date(2026, time.January, 1, 12, 30, 0, 0, time.UTC)), JustTime(time.Date(2026, time.January, 1, 12, 30, 0, 0, time.UTC))}),
			output: url.Values{
				"variable1": {"value1", "123", "2026-01-01", "12:30:00"},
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
			output: url.Values{
				"variable1": {"value1,123,2026-01-01,12:30:00"},
			},
			success: true,
		},
		{
			description: "Special encoder value",
			input: Tag{
				Name: "variable1",
			},
			value: reflect.ValueOf(SpecialArray{"value1", "value2"}),
			output: url.Values{
				"variable1[0]": {"value1"},
				"variable1[1]": {"value2"},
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
			output := url.Values{}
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

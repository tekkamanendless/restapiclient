// package path parses the path parameter tags.
package path

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/tekkamanendless/restapiclient/reflecthelper"
)

// Tag is a struct that represents a path parameter tag.
type Tag struct {
	Name  string  // The name of the path parameter.
	Value *string // The value of the path parameter.
}

func ParseTag(tagString string) (Tag, error) {
	output := Tag{
		Name:  "",
		Value: nil,
	}

	tagString = strings.TrimSpace(tagString)
	topLevelParts := strings.SplitN(tagString, ",", 2)
	output.Name = strings.TrimSpace(topLevelParts[0])
	if strings.Contains(output.Name, ":") {
		parts := strings.SplitN(output.Name, ":", 2)
		output.Name = strings.TrimSpace(parts[0])
		output.Value = new(strings.TrimSpace(parts[1]))
	}
	if output.Name == "" {
		return output, fmt.Errorf("path parameter name is required")
	}

	if len(topLevelParts) > 1 {
		return output, fmt.Errorf("unsupported path parameter extra: %s", topLevelParts[1])
	}

	return output, nil
}

func ApplyTag(tag Tag, value reflect.Value, pathParamsMap map[string]string) error {
	if tag.Value != nil {
		pathParamsMap[tag.Name] = *tag.Value
		return nil
	}

	stringValue, err := reflecthelper.ReflectValueToString(value)
	if err != nil {
		return fmt.Errorf("failed to convert value to string: %w", err)
	}
	pathParamsMap[tag.Name] = stringValue
	return nil
}

package query

import (
	"fmt"
	"net/url"
	"reflect"
	"strings"

	"github.com/tekkamanendless/restapiclient/reflecthelper"
)

// Tag is a struct that represents a query parameter tag.
type Tag struct {
	Name           string  // The name of the query parameter.
	CommaSeparated bool    // Whether to comma-separate the values (if the value is a slice).
	OmitEmpty      bool    // Whether to omit the query parameter if the value is empty.
	Value          *string // The value of the query parameter.
}

func ParseTag(tagString string) (Tag, error) {
	output := Tag{
		Name:           "",
		CommaSeparated: false,
		OmitEmpty:      false,
		Value:          nil,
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
		return output, fmt.Errorf("query parameter name is required")
	}

	if len(topLevelParts) > 1 {
		extrasString := strings.TrimSpace(topLevelParts[1])
		if len(extrasString) > 0 {
			queryParameterExtraMap, err := parseTagExtras(extrasString)
			if err != nil {
				return output, fmt.Errorf("failed to parse query parameter extra: %w", err)
			}

			for queryParameterExtra := range queryParameterExtraMap {
				switch queryParameterExtra {
				case "comma":
					output.CommaSeparated = true
				case "omitempty":
					output.OmitEmpty = true
				default:
					return output, fmt.Errorf("unsupported query parameter extra: %s", queryParameterExtra)
				}
			}
		}
	}

	return output, nil
}

func ApplyTag(tag Tag, value reflect.Value, queryParameters *url.Values) error {
	if tag.Value != nil {
		if *tag.Value != "" || !tag.OmitEmpty {
			queryParameters.Add(tag.Name, *tag.Value)
		}
		return nil
	}

	if value.Kind() == reflect.Slice {
		var individualValues []string
		for i := 0; i < value.Len(); i++ {
			switch v := value.Index(i).Interface().(type) {
			case QueryEncoder:
				emptyParams := url.Values{}
				err := v.EncodeValues(tag.Name, &emptyParams)
				if err != nil {
					return fmt.Errorf("failed to encode value: %w", err)
				}
				if len(emptyParams) > 0 {
					individualValues = append(individualValues, emptyParams[tag.Name]...)
				}
			default:
				stringValue, err := reflecthelper.ReflectValueToString(value.Index(i))
				if err != nil {
					return fmt.Errorf("failed to convert value to string: %w", err)
				}
				individualValues = append(individualValues, stringValue)
			}
		}

		if !tag.CommaSeparated {
			for _, individualValue := range individualValues {
				queryParameters.Add(tag.Name, individualValue)
			}
		} else {
			if len(individualValues) > 0 || !tag.OmitEmpty {
				queryParameters.Add(tag.Name, strings.Join(individualValues, ","))
			}
		}
		return nil
	}

	if value.IsZero() && tag.OmitEmpty {
		// We have been asked to omit empty values.
		return nil
	}

	switch v := value.Interface().(type) {
	case QueryEncoder:
		emptyParams := url.Values{}
		err := v.EncodeValues(tag.Name, &emptyParams)
		if err != nil {
			return fmt.Errorf("failed to encode value: %w", err)
		}
		if len(emptyParams) > 0 {
			for name, values := range emptyParams {
				for _, stringValue := range values {
					queryParameters.Add(name, stringValue)
				}
			}
		}
	default:
		stringValue, err := reflecthelper.ReflectValueToString(value)
		if err != nil {
			return fmt.Errorf("failed to convert value to string: %w", err)
		}
		queryParameters.Add(tag.Name, stringValue)
	}
	return nil
}

func parseTagExtras(tagValue string) (map[string]bool, error) {
	tagExtrasMap := map[string]bool{}

	tagExtras := strings.Split(tagValue, ",")
	for i, tagExtra := range tagExtras {
		tagExtra = strings.TrimSpace(tagExtra)
		if len(tagExtra) == 0 {
			return nil, fmt.Errorf("invalid tag syntax: %s", tagValue)
		}
		tagExtras[i] = tagExtra
	}

	for _, tagExtra := range tagExtras {
		tagExtrasMap[tagExtra] = true
	}

	return tagExtrasMap, nil
}

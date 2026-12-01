package restapiclient

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

// RequestInput is the full input for a request, parsed from an input struct using
// various "api" tagged fields.
type RequestInput struct {
	Method      string      // The HTTP method to use for the request.
	Path        string      // The path to use for the request.
	QueryParams url.Values  // The query parameters to use for the request.
	Headers     http.Header // The headers to use for the request.
	Body        []byte      // The body to use for the request.
}

// ParseRequestInput parses the input struct into a RequestInput struct.
//
// The following tags are supported:
//
//   - `api:"httpmethod[:<method>]"` The HTTP method to use for the request.
//     If the method is provided in the tag, then it will be used as-is.  You may use a blank identifier ("_") instead of a named field.
//   - `api:"httppath[:<path>]"` The path to use for the request.
//     If the path is provided in the tag, then it will be used as-is.  You may use a blank identifier ("_") instead of a named field.
//   - `api:"header:<name>[,<extra>]"` The header to use for the request.  Use "omitempty" to omit the header if the field is empty.
//     If the name is provided in the tag, then it will be used as-is.  You may use a blank identifier ("_") instead of a named field.
//     You may specify multiple fields with the same header name, and they will all be included in the request.
//   - `api:"path:<name>"` The path parameter to use for the request.
//     The path parameter should be sepcified in the `api:"httppath"` tag surrounded by squiggly brackets, such as `{name}`.
//   - `api:"query:<name>[,<extra>]"` The query parameter to use for the request.
//     Use "omitempty" to omit the query parameter if the field is empty.
//     If this is a slice type, then the query parameter will be sent multiple times, once for each value in the slice.
//     However, if "comma" is set, then the values will be joined with a comma and only a single query parameter will be sent.
//   - `api:"body"` The body to use for the request.
//     This will be encoded according to the Content-Type header of the request.
//
// You do not have to specify the body directly via `api:"body"`; however, if you do, then it provides you with full control over how
// the body is encoded.
//
// If you do not specify the body directly via `api:"body"`, then the following rules will be applied.
// If the input struct has any "form" or "json" tagged fields, then those fields will be used to build the body of the request using the
// appropriate content type.  Only those tagged fields will be included; other fields will be ignored.
func ParseRequestInput(input any) (RequestInput, error) {
	requestInput := RequestInput{
		Method:      "",
		Path:        "",
		QueryParams: url.Values{},
		Headers:     http.Header{},
		Body:        nil,
	}
	supportedTags := []string{"form", "json"}

	inputValue := reflect.ValueOf(input)
	for inputValue.Kind() == reflect.Ptr {
		inputValue = inputValue.Elem()
	}
	if inputValue.Kind() != reflect.Struct {
		return requestInput, fmt.Errorf("input must be a struct")
	}

	tagFieldsMap := map[string][]reflect.StructField{}
	var bodyInterface any

	pathParamsMap := map[string]string{}

	// First pass: parse all the "api" tagged fields.
	relevantStructFields := reflectListAllBlankStructFields(inputValue)
	relevantStructFields = append(relevantStructFields, reflect.VisibleFields(inputValue.Type())...)
	for _, structField := range relevantStructFields {
		fieldValue := inputValue.FieldByName(structField.Name)

		for _, tagName := range supportedTags {
			if _, ok := structField.Tag.Lookup(tagName); ok {
				tagFieldsMap[tagName] = append(tagFieldsMap[tagName], structField)
			}
		}

		apiTag := structField.Tag.Get("api")
		if apiTag == "" {
			continue
		}

		apiTagParts := strings.SplitN(apiTag, ":", 2)

		apiTagName := strings.TrimSpace(apiTagParts[0])
		var apiTagValue string
		if len(apiTagParts) > 1 {
			apiTagValue = strings.TrimSpace(apiTagParts[1])
		}

		switch apiTagName {
		case "httpmethod":
			if apiTagValue != "" {
				requestInput.Method = strings.ToUpper(apiTagValue)
			} else {
				stringValue, err := reflectValueToString(fieldValue)
				if err != nil {
					return requestInput, fmt.Errorf("failed to convert value to string: %w", err)
				}
				requestInput.Method = strings.ToUpper(stringValue)
			}
		case "httppath":
			if apiTagValue != "" {
				requestInput.Path = apiTagValue
			} else {
				stringValue, err := reflectValueToString(fieldValue)
				if err != nil {
					return requestInput, fmt.Errorf("failed to convert value to string: %w", err)
				}
				requestInput.Path = stringValue
			}
		case "path":
			pathParameterParts := strings.SplitN(apiTagValue, ",", 2)
			pathParameterName := strings.TrimSpace(pathParameterParts[0])
			var pathParameterExtraString string
			if len(pathParameterParts) > 1 {
				pathParameterExtraString = strings.TrimSpace(pathParameterParts[1])
			}
			if len(pathParameterExtraString) > 0 {
				return requestInput, fmt.Errorf("unsupported path parameter extra: %s", pathParameterExtraString)
			}

			stringValue, err := reflectValueToString(fieldValue)
			if err != nil {
				return requestInput, fmt.Errorf("failed to convert value to string: %w", err)
			}
			pathParamsMap[pathParameterName] = stringValue
		case "query":
			queryParameterParts := strings.SplitN(apiTagValue, ",", 2)
			queryParameterName := strings.TrimSpace(queryParameterParts[0])
			var queryParameterExtraString string
			if len(queryParameterParts) > 1 {
				queryParameterExtraString = strings.TrimSpace(queryParameterParts[1])
			}
			var queryParameterExtraMap map[string]bool
			if len(queryParameterExtraString) > 0 {
				var err error
				queryParameterExtraMap, err = parseTagExtras(queryParameterExtraString)
				if err != nil {
					return requestInput, fmt.Errorf("failed to parse query parameter extra: %w", err)
				}
			}

			isCommaSeparated := false
			isOmitEmpty := false
			for queryParameterExtra := range queryParameterExtraMap {
				switch queryParameterExtra {
				case "comma":
					isCommaSeparated = true
				case "omitempty":
					isOmitEmpty = true
				default:
					return requestInput, fmt.Errorf("unsupported query parameter extra: %s", queryParameterExtra)
				}
			}

			if fieldValue.Kind() == reflect.Slice {
				var individualValues []string
				for i := 0; i < fieldValue.Len(); i++ {
					switch v := fieldValue.Index(i).Interface().(type) {
					case QueryEncoder:
						emptyParams := url.Values{}
						err := v.EncodeValues(queryParameterName, &emptyParams)
						if err != nil {
							return requestInput, fmt.Errorf("failed to encode value: %w", err)
						}
						if len(emptyParams) > 0 {
							individualValues = append(individualValues, emptyParams[queryParameterName]...)
						}
					default:
						stringValue, err := reflectValueToString(fieldValue.Index(i))
						if err != nil {
							return requestInput, fmt.Errorf("failed to convert value to string: %w", err)
						}
						individualValues = append(individualValues, stringValue)
					}
				}

				if !isCommaSeparated {
					for _, individualValue := range individualValues {
						requestInput.QueryParams.Add(queryParameterName, individualValue)
					}
				} else {
					if len(individualValues) > 0 || !isOmitEmpty {
						requestInput.QueryParams.Add(queryParameterName, strings.Join(individualValues, ","))
					}
				}
			} else {
				if fieldValue.IsZero() && isOmitEmpty {
					// We have been asked to omit empty values.
				} else {
					switch v := fieldValue.Interface().(type) {
					case QueryEncoder:
						emptyParams := url.Values{}
						err := v.EncodeValues(queryParameterName, &emptyParams)
						if err != nil {
							return requestInput, fmt.Errorf("failed to encode value: %w", err)
						}
						if len(emptyParams) > 0 {
							for _, stringValue := range emptyParams[queryParameterName] {
								requestInput.QueryParams.Add(queryParameterName, stringValue)
							}
						}
					default:
						stringValue, err := reflectValueToString(fieldValue)
						if err != nil {
							return requestInput, fmt.Errorf("failed to convert value to string: %w", err)
						}
						requestInput.QueryParams.Add(queryParameterName, stringValue)
					}
				}
			}
		case "header":
			headerParts := strings.SplitN(apiTagValue, ",", 2)
			headerName := strings.TrimSpace(headerParts[0])
			var headerValue string
			if strings.Contains(headerName, ":") {
				headerNameParts := strings.SplitN(headerName, ":", 2)
				headerName = strings.TrimSpace(headerNameParts[0])
				headerValue = strings.TrimSpace(headerNameParts[1])
			}

			var headerExtraString string
			if len(headerParts) > 1 {
				headerExtraString = strings.TrimSpace(headerParts[1])
			}
			if len(headerExtraString) > 0 {
				return requestInput, fmt.Errorf("unsupported header extra: %s", headerExtraString)
			}

			if headerValue != "" {
				if !slices.Contains(requestInput.Headers.Values(headerName), headerValue) {
					requestInput.Headers.Add(headerName, headerValue)
				}
			} else {
				stringValue, err := reflectValueToString(fieldValue)
				if err != nil {
					return requestInput, fmt.Errorf("failed to convert value to string: %w", err)
				}
				if !slices.Contains(requestInput.Headers.Values(headerName), stringValue) {
					requestInput.Headers.Add(headerName, stringValue)
				}
			}
		case "body":
			bodyInterface = fieldValue.Interface()
		}
	}

	// Second pass: apply any logic.
	if len(tagFieldsMap["form"]) > 0 {
		if requestInput.Method == "" {
			requestInput.Method = http.MethodPost
		}
		if requestInput.Headers.Get("Content-Type") == "" {
			requestInput.Headers.Set("Content-Type", "application/x-www-form-urlencoded")
		}

		form := url.Values{}
		for _, structField := range tagFieldsMap["form"] {
			fieldValue := inputValue.FieldByName(structField.Name)

			tag := structField.Tag.Get("form")
			tagParts := strings.SplitN(tag, ",", 2)

			tagName := strings.TrimSpace(tagParts[0])
			tagExtraMap := map[string]bool{}
			if len(tagParts) > 1 {
				var err error
				tagExtraMap, err = parseTagExtras(tagParts[1])
				if err != nil {
					return requestInput, fmt.Errorf("failed to parse tag extras: %w", err)
				}
			}

			if tagName == "-" {
				continue
			}

			skipField := false
			for tagExtra := range tagExtraMap {
				switch tagExtra {
				case "omitempty":
					if fieldValue.IsZero() {
						skipField = true
					}
				default:
					return requestInput, fmt.Errorf("unsupported form tag extra: %s", tagExtra)
				}
			}
			if skipField {
				continue
			}

			stringValue, err := reflectValueToString(fieldValue)
			if err != nil {
				return requestInput, fmt.Errorf("failed to convert value to string: %w", err)
			}
			form.Set(tagName, stringValue)
		}
		requestInput.Body = []byte(form.Encode())
	} else if len(tagFieldsMap["json"]) > 0 {
		if requestInput.Method == "" {
			requestInput.Method = http.MethodPost
		}
		if requestInput.Headers.Get("Content-Type") == "" {
			requestInput.Headers.Set("Content-Type", "application/json")
		}

		// Build a struct with the fields from the "json" tagged fields.
		bodyStructType := reflect.StructOf(tagFieldsMap["json"])
		bodyStructValue := reflect.New(bodyStructType).Elem()
		for _, structField := range tagFieldsMap["json"] {
			bodyStructValue.FieldByName(structField.Name).Set(inputValue.FieldByName(structField.Name))
		}
		jsonBytes, err := json.Marshal(bodyStructValue.Interface())
		if err != nil {
			return requestInput, fmt.Errorf("failed to marshal body: %w", err)
		}
		requestInput.Body = jsonBytes
	} else if bodyInterface != nil {
		if requestInput.Method == "" {
			requestInput.Method = http.MethodPost
		}

		contentType := requestInput.Headers.Get("Content-Type")

		newContentType, newBytes, err := ConvertBodyToBytes(contentType, bodyInterface)
		if err != nil {
			return requestInput, fmt.Errorf("failed to convert body to bytes: %w", err)
		}
		if contentType == "" && newContentType != "" {
			requestInput.Headers.Set("Content-Type", newContentType)
		}
		requestInput.Body = newBytes
	}

	if requestInput.Method == "" {
		requestInput.Method = http.MethodGet
	}
	for name, value := range pathParamsMap {
		requestInput.Path = strings.ReplaceAll(requestInput.Path, "{"+name+"}", url.PathEscape(value))
	}

	return requestInput, nil
}

func reflectValueToString(value reflect.Value) (string, error) {
	if value.Kind() == reflect.String {
		return value.String(), nil
	} else if v, ok := reflect.TypeAssert[string](value); ok {
		return v, nil
	} else if v, ok := reflect.TypeAssert[int](value); ok {
		return strconv.Itoa(v), nil
	} else if v, ok := reflect.TypeAssert[int64](value); ok {
		return strconv.FormatInt(v, 10), nil
	} else if v, ok := reflect.TypeAssert[float64](value); ok {
		return strconv.FormatFloat(v, 'f', -1, 64), nil
	} else if v, ok := reflect.TypeAssert[fmt.Stringer](value); ok {
		return v.String(), nil
	}

	return "", fmt.Errorf("unsupported value type: %s", value.Type())
}

func reflectListAllBlankStructFields(value reflect.Value) []reflect.StructField {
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
			blankStructFields = append(blankStructFields, reflectListAllBlankStructFields(value.FieldByName(structField.Name))...)
			continue
		}
	}

	return blankStructFields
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

// ConvertBodyToBytes converts the body interface to bytes, and returns the content type and bytes.
//
// If contentType is set, then the content will be encoded according to the content type.
//
// If contentType is not set, then the content will be encoded as best we can.
// This has support for:
//
//   - RawBytes
//   - *RawBytes
//   - []byte
//   - *[]byte
//   - string
//   - *string
//   - url.Values
//   - *url.Values
//   - fmt.Stringer
//
// If the body interface is not one of the supported types, then an error will be returned.
func ConvertBodyToBytes(contentType string, bodyInterface any) (newContentType string, newBytes []byte, err error) {
	// Assume that the new content type is the same as the old content type.
	newContentType = contentType

	// Make the content type clear.  We're going to strip out the encoding part, for example.
	{
		parts := strings.SplitN(contentType, ";", 2)
		contentType = strings.TrimSpace(parts[0])

		if strings.HasPrefix(contentType, "text/") {
			contentType = "text/plain"
		}
	}

	switch contentType {
	case "application/json":
		switch v := bodyInterface.(type) {
		case RawBytes:
			newBytes = v
		case *RawBytes:
			newBytes = *v
		case []byte:
			newBytes = v
		case *[]byte:
			newBytes = *v
		case fmt.Stringer:
			newBytes = []byte(v.String())
		default:
			jsonBytes, err := json.Marshal(bodyInterface)
			if err != nil {
				return "", nil, fmt.Errorf("failed to marshal body to JSON: %w", err)
			}
			newBytes = jsonBytes
		}
	case "application/x-www-form-urlencoded":
		switch v := bodyInterface.(type) {
		case RawBytes:
			newBytes = v
		case *RawBytes:
			newBytes = *v
		case []byte:
			newBytes = v
		case *[]byte:
			newBytes = *v
		case url.Values:
			newBytes = []byte(v.Encode())
		case *url.Values:
			newBytes = []byte(v.Encode())
		case string:
			newBytes = []byte(v)
		case *string:
			newBytes = []byte(*v)
		case fmt.Stringer:
			newBytes = []byte(v.String())
		default:
			return "", nil, fmt.Errorf("unsupported input type %T for content type: %s", bodyInterface, contentType)
		}
	case "multipart/form-data":
		switch v := bodyInterface.(type) {
		case RawBytes:
			newBytes = v
		case *RawBytes:
			newBytes = *v
		case []byte:
			newBytes = v
		case *[]byte:
			newBytes = *v
		case string:
			newBytes = []byte(v)
		case *string:
			newBytes = []byte(*v)
		case fmt.Stringer:
			newBytes = []byte(v.String())
		default:
			return "", nil, fmt.Errorf("unsupported input type %T for content type: %s", bodyInterface, contentType)
		}
	case "text/plain":
		switch v := bodyInterface.(type) {
		case RawBytes:
			newBytes = v
		case *RawBytes:
			newBytes = *v
		case []byte:
			newBytes = v
		case *[]byte:
			newBytes = *v
		case string:
			newBytes = []byte(v)
		case *string:
			newBytes = []byte(*v)
		case fmt.Stringer:
			newBytes = []byte(v.String())
		default:
			return "", nil, fmt.Errorf("unsupported input type %T for content type: %s", bodyInterface, contentType)
		}
	default:
		switch v := bodyInterface.(type) {
		case RawBytes:
			newContentType = "application/octet-stream"
			newBytes = v
		case *RawBytes:
			newContentType = "application/octet-stream"
			newBytes = *v
		case []byte:
			newContentType = "application/octet-stream"
			newBytes = v
		case *[]byte:
			newContentType = "application/octet-stream"
			newBytes = *v
		case string:
			newContentType = "text/plain"
			newBytes = []byte(v)
		case *string:
			newContentType = "text/plain"
			newBytes = []byte(*v)
		case url.Values:
			newContentType = "application/x-www-form-urlencoded"
			newBytes = []byte(v.Encode())
		case *url.Values:
			newContentType = "application/x-www-form-urlencoded"
			newBytes = []byte(v.Encode())
		case fmt.Stringer:
			newContentType = "text/plain"
			newBytes = []byte(v.String())
		default:
			return "", nil, fmt.Errorf("unsupported input type %T for content type: %s", bodyInterface, contentType)
		}
	}

	return newContentType, newBytes, nil
}

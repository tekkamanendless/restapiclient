package restapiclient

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"strings"

	"github.com/tekkamanendless/restapiclient/reflecthelper"
	"github.com/tekkamanendless/restapiclient/tag/header"
	"github.com/tekkamanendless/restapiclient/tag/path"
	"github.com/tekkamanendless/restapiclient/tag/query"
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
//   - `header:"<name>[,<extra>]"` The header to use for the request.  Use "omitempty" to omit the header if the field is empty.
//     If the name is provided in the tag, then it will be used as-is.  You may use a blank identifier ("_") instead of a named field.
//     You may specify multiple fields with the same header name, and they will all be included in the request.
//   - `api:"header:<name>[,<extra>]"` The header to use for the request.  Use "omitempty" to omit the header if the field is empty.
//     If the name is provided in the tag, then it will be used as-is.  You may use a blank identifier ("_") instead of a named field.
//     You may specify multiple fields with the same header name, and they will all be included in the request.
//   - `path:"name"` The path parameter to use for the request.
//   - `api:"path:<name>"` The path parameter to use for the request.
//     The path parameter should be sepcified in the `api:"httppath"` tag surrounded by squiggly brackets, such as `{name}`.
//   - `query:"name[,<extra>]"` The query parameter to use for the request.
//     Use "omitempty" to omit the query parameter if the field is empty.
//     If this is a slice type, then the query parameter will be sent multiple times, once for each value in the slice.
//     However, if "comma" is set, then the values will be joined with a comma and only a single query parameter will be sent.
//   - `api:"query:<name>[,<extra>]"` The query parameter to use for the request.
//     Use "omitempty" to omit the query parameter if the field is empty.
//     If this is a slice type, then the query parameter will be sent multiple times, once for each value in the slice.
//     However, if "comma" is set, then the values will be joined with a comma and only a single query parameter will be sent.
//   - `api:"body"` The body to use for the request.
//     This will be encoded according to the Content-Type header of the request.
//   - `api:"bodyprefix[:<prefix>]"` The prefix to use for the body.
//     This will be prepended to the body of the request.
//     This is useful for XML encoding to add the XML header.
//
// You do not have to specify the body directly via `api:"body"`; however, if you do, then it provides you with full control over how
// the body is encoded.
//
// If you do not specify the body directly via `api:"body"`, then the following rules will be applied.
// If the input struct has any "form", "json", or "xml" tagged fields, then those fields will be used to build the body of the request using the
// appropriate content type.  Only those tagged fields will be included; other fields will be ignored.
func ParseRequestInput(input any) (RequestInput, error) {
	requestInput := RequestInput{
		Method:      "",
		Path:        "",
		QueryParams: url.Values{},
		Headers:     http.Header{},
		Body:        nil,
	}
	supportedBodyTags := []string{"form", "json", "xml"}

	inputValue := reflect.ValueOf(input)
	for inputValue.Kind() == reflect.Pointer {
		inputValue = inputValue.Elem()
	}
	if inputValue.Kind() != reflect.Struct {
		return requestInput, fmt.Errorf("input must be a struct")
	}

	tagFieldsMap := map[string][]reflect.StructField{}
	var bodyPrefix []byte
	var bodyInterface any

	pathParamsMap := map[string]string{}

	// First pass: parse all the "api" tagged fields.
	relevantStructFields := reflecthelper.ReflectListAllBlankStructFields(inputValue)
	relevantStructFields = append(relevantStructFields, reflect.VisibleFields(inputValue.Type())...)
	for _, structField := range relevantStructFields {
		fieldValue := inputValue.FieldByName(structField.Name)

		if apiTag := structField.Tag.Get("api"); apiTag != "" && apiTag != "-" {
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
					stringValue, err := reflecthelper.ReflectValueToString(fieldValue)
					if err != nil {
						return requestInput, fmt.Errorf("failed to convert value to string: %w", err)
					}
					requestInput.Method = strings.ToUpper(stringValue)
				}
			case "httppath":
				if apiTagValue != "" {
					requestInput.Path = apiTagValue
				} else {
					stringValue, err := reflecthelper.ReflectValueToString(fieldValue)
					if err != nil {
						return requestInput, fmt.Errorf("failed to convert value to string: %w", err)
					}
					requestInput.Path = stringValue
				}
			case "path":
				tag, err := path.ParseTag(apiTagValue)
				if err != nil {
					return requestInput, fmt.Errorf("failed to parse query tag: %w", err)
				}

				err = path.ApplyTag(tag, fieldValue, pathParamsMap)
				if err != nil {
					return requestInput, fmt.Errorf("failed to apply query tag: %w", err)
				}
			case "query":
				tag, err := query.ParseTag(apiTagValue)
				if err != nil {
					return requestInput, fmt.Errorf("failed to parse query tag: %w", err)
				}

				err = query.ApplyTag(tag, fieldValue, &requestInput.QueryParams)
				if err != nil {
					return requestInput, fmt.Errorf("failed to apply query tag: %w", err)
				}
			case "header":
				tag, err := header.ParseTag(apiTagValue)
				if err != nil {
					return requestInput, fmt.Errorf("failed to parse header tag: %w", err)
				}

				err = header.ApplyTag(tag, fieldValue, &requestInput.Headers)
				if err != nil {
					return requestInput, fmt.Errorf("failed to apply query tag: %w", err)
				}
			case "bodyprefix":
				if apiTagValue != "" {
					bodyPrefix = []byte(apiTagValue)
				} else {
					stringValue, err := reflecthelper.ReflectValueToString(fieldValue)
					if err != nil {
						return requestInput, fmt.Errorf("failed to convert value to string: %w", err)
					}
					bodyPrefix = []byte(stringValue)
				}
			case "body":
				bodyInterface = fieldValue.Interface()
			default:
				return requestInput, fmt.Errorf("unsupported api tag: %s", apiTagName)
			}
		} else {
			for _, tagName := range supportedBodyTags {
				if _, ok := structField.Tag.Lookup(tagName); ok {
					tagFieldsMap[tagName] = append(tagFieldsMap[tagName], structField)
				}
			}

			if tagString := structField.Tag.Get("path"); tagString != "" {
				tag, err := path.ParseTag(tagString)
				if err != nil {
					return requestInput, fmt.Errorf("failed to parse path tag: %w", err)
				}

				err = path.ApplyTag(tag, fieldValue, pathParamsMap)
				if err != nil {
					return requestInput, fmt.Errorf("failed to apply path tag: %w", err)
				}
			}
			if tagString := structField.Tag.Get("query"); tagString != "" {
				tag, err := query.ParseTag(tagString)
				if err != nil {
					return requestInput, fmt.Errorf("failed to parse query tag: %w", err)
				}

				err = query.ApplyTag(tag, fieldValue, &requestInput.QueryParams)
				if err != nil {
					return requestInput, fmt.Errorf("failed to apply query tag: %w", err)
				}
			}
			if tagString := structField.Tag.Get("header"); tagString != "" {
				tag, err := header.ParseTag(tagString)
				if err != nil {
					return requestInput, fmt.Errorf("failed to parse header tag: %w", err)
				}

				err = header.ApplyTag(tag, fieldValue, &requestInput.Headers)
				if err != nil {
					return requestInput, fmt.Errorf("failed to apply header tag: %w", err)
				}
			}

			// TODO: Consider failing if there are NO known tags on a struct field.
		}
	}

	// Remove duplicate headers.
	requestInput.Headers = removeDuplicateHeaders(requestInput.Headers)

	// TODO: Consider some kind of logic to choose the body encoding based on the headers
	// TODO: if both `json` and `xml` tags are present.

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

			tagString := structField.Tag.Get("form")
			tag, err := query.ParseTag(tagString)
			if err != nil {
				return requestInput, fmt.Errorf("failed to parse form tag: %w", err)
			}

			err = query.ApplyTag(tag, fieldValue, &form)
			if err != nil {
				return requestInput, fmt.Errorf("failed to apply form tag: %w", err)
			}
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
			return requestInput, fmt.Errorf("failed to marshal JSON body: %w", err)
		}
		requestInput.Body = jsonBytes
	} else if len(tagFieldsMap["xml"]) > 0 {
		if requestInput.Method == "" {
			requestInput.Method = http.MethodPost
		}
		if requestInput.Headers.Get("Content-Type") == "" {
			requestInput.Headers.Set("Content-Type", "application/xml")
		}

		// Build a struct with the fields from the "xml" tagged fields.
		bodyStructType := reflect.StructOf(tagFieldsMap["xml"])
		bodyStructValue := reflect.New(bodyStructType).Elem()
		for _, structField := range tagFieldsMap["xml"] {
			bodyStructValue.FieldByName(structField.Name).Set(inputValue.FieldByName(structField.Name))
		}
		xmlBytes, err := xml.Marshal(bodyStructValue.Interface())
		if err != nil {
			return requestInput, fmt.Errorf("failed to marshal XML body: %w", err)
		}
		requestInput.Body = xmlBytes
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

	// If we were given a body prefix, then prepend it to the body.
	if len(bodyPrefix) > 0 {
		requestInput.Body = append(bodyPrefix, requestInput.Body...)
	}

	return requestInput, nil
}

// getCanonicalContentType returns the canonical content type for the given content type.
//
// This is for our internal use only and does not use any kind of standards.
//
// This strips any encoding or parameters from the content type and returns one of the following:
//
//   - application/json
//   - application/xml
//   - text/plain
//   - (the original content type)
func getCanonicalContentType(contentType string) string {
	// Strip out any encoding or parameters.
	parts := strings.SplitN(contentType, ";", 2)
	contentType = strings.TrimSpace(parts[0])

	if strings.HasPrefix(contentType, "text/json") {
		return "application/json"
	} else if strings.HasPrefix(contentType, "text/xml") {
		return "application/xml"
	} else if strings.HasSuffix(contentType, "+json") {
		return "application/json"
	} else if strings.HasSuffix(contentType, "+xml") {
		return "application/xml"
	} else if strings.HasPrefix(contentType, "text/") {
		return "text/plain"
	}
	return contentType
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
	// We will NOT be actually setting this content type anywhere, so it's just for us to work with
	// in this function.
	contentType = getCanonicalContentType(contentType)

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
				return "", nil, fmt.Errorf("failed to marshal JSON body: %w", err)
			}
			newBytes = jsonBytes
		}
	case "application/xml":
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
			xmlBytes, err := xml.Marshal(bodyInterface)
			if err != nil {
				return "", nil, fmt.Errorf("failed to marshal XML body: %w", err)
			}
			newBytes = xmlBytes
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

func removeDuplicateHeaders(headers http.Header) http.Header {
	usedHeaders := map[string]map[string]bool{}

	newHeaders := http.Header{}
	for name, values := range headers {
		if _, ok := usedHeaders[name]; !ok {
			usedHeaders[name] = map[string]bool{}
		}
		for _, value := range values {
			if _, ok := usedHeaders[name][value]; !ok {
				usedHeaders[name][value] = true
				newHeaders.Add(name, value)
			}
		}
	}
	return newHeaders
}

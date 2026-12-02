package restapiclient

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"time"

	"github.com/cenkalti/backoff/v5"
	"github.com/tekkamanendless/httperror"
)

// clientStruct is an client for a REST API.
//
// It will also work with any HTTP server.
type clientStruct struct {
	Options []Option // This is a list of Options to apply, if any.
}

var _ Client = (*clientStruct)(nil)

// New returns a new Client.
func New(options ...Option) Client {
	return &clientStruct{
		Options: options,
	}
}

// Config implements the Client interface.
func (c *clientStruct) Config() RequestConfig {
	requestConfig := RequestConfig{
		BackOffIsPermanentErrorFunction: nil, // There is no permanent error function.
		BackOffOptions:                  []backoff.RetryOption{backoff.WithMaxElapsedTime(1 * time.Minute)},
		BaseURL:                         "", // There is no base URL.
		Header:                          http.Header{},
		QueryParameters:                 url.Values{},
		HTTPClient:                      &http.Client{},
		ErrorFunction:                   nil, // There is no custom error function.
	}
	for _, option := range c.Options {
		option(&requestConfig)
	}
	return requestConfig
}

// WithOptions implements the Client interface.
func (c *clientStruct) WithOptions(options ...Option) Client {
	// Create a new Client.
	newClient := clientStruct{
		Options: make([]Option, 0, len(c.Options)+len(options)), // Allocate space for existing and new options.
	}
	// Copy the existing options.
	newClient.Options = append(newClient.Options, c.Options...)
	// Add the new options.
	newClient.Options = append(newClient.Options, options...)
	return &newClient
}

// defaultErrorFunction is the default error function if none is provided.
func defaultErrorFunction(response *http.Response) error {
	err := httperror.ErrorFromStatus(response.StatusCode)
	return err
}

// isNil returns true if the value is truly nil.
//
// This includes an untyped nil as well as a nil value of a nil-able type.
func isNil(v any) bool {
	if v == nil {
		return true
	}

	val := reflect.ValueOf(v)
	switch val.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return val.IsNil()
	}

	return false
}

// Do implements the Client interface.
func (c *clientStruct) Do(ctx context.Context, method string, path string, input any, output any, options ...Option) error {
	requestConfig := c.Config()
	for _, option := range options {
		option(&requestConfig)
	}

	var reader io.Reader
	if !isNil(input) {
		contentType := requestConfig.Header.Get("Content-Type")

		if contentType != "" {
			// We were given a content type, so run it through our converter.
			// This should Do The Right Thing cleanly for the cases that we support.
			_, newBytes, err := ConvertBodyToBytes(contentType, input)
			if err != nil {
				return fmt.Errorf("%w: could not convert body to bytes: %w", ErrClientInvalidInput, err)
			}
			reader = bytes.NewReader(newBytes)
		} else {
			// We were not given a content type, so we need to guess what it is.
			// For backward compatibility, we default to application/json except for very specific cases.
			var newContentType string
			var newBytes []byte

			switch v := input.(type) {
			case RawBytes:
				newContentType = "application/json"
				newBytes = v
			case *RawBytes:
				newContentType = "application/json"
				newBytes = *v
			case []byte:
				newContentType = "application/json"
				newBytes = v
			case *[]byte:
				newContentType = "application/json"
				newBytes = *v
			case url.Values:
				newContentType = "application/x-www-form-urlencoded"
				newBytes = []byte(v.Encode())
			case *url.Values:
				newContentType = "application/x-www-form-urlencoded"
				newBytes = []byte(v.Encode())
			default:
				newContentType = "application/json"
				var err error
				newBytes, err = json.Marshal(input)
				if err != nil {
					return fmt.Errorf("%w: could not marshal body to JSON: %w", ErrClientInvalidInput, err)
				}
			}

			if newContentType != "" {
				requestConfig.Header.Set("Content-Type", newContentType)
			}
			reader = bytes.NewReader(newBytes)
		}
	}

	var targetURL string
	if strings.Contains(path, "://") {
		targetURL = path
	} else {
		targetURL = strings.TrimRight(requestConfig.BaseURL, "/")
		if strings.TrimLeft(path, "/") != "" {
			targetURL += "/" + strings.TrimLeft(path, "/")
		}
	}
	if value := requestConfig.QueryParameters.Encode(); value != "" {
		if strings.Contains(targetURL, "?") {
			targetURL += "&"
		} else {
			targetURL += "?"
		}
		targetURL += value
	}

	request, err := http.NewRequest(method, targetURL, reader)
	if err != nil {
		return fmt.Errorf("%w: could not create request: %w", ErrClient, err)
	}
	for key, values := range requestConfig.Header {
		request.Header.Del(key)
		for _, value := range values {
			slog.LogAttrs(ctx, slog.LevelDebug, fmt.Sprintf("Header: %s: %s", key, value))
			request.Header.Add(key, value)
		}
	}

	retryCount := 0
	_, err = backoff.Retry(ctx, func() (bool, error) {
		response, err := func() (*http.Response, error) {
			dumpRequestIfEnabled(ctx, request)

			slog.LogAttrs(ctx, slog.LevelDebug, fmt.Sprintf("Making request [retry %d]: %s %s %v", retryCount, method, targetURL, request.Header))
			response, err := requestConfig.HTTPClient.Do(request)
			if err != nil {
				return nil, err
			}

			dumpResponseIfEnabled(ctx, response)

			return response, nil
		}()
		// If we failed at any point so far, then this is a permanent error; we can't retry it.
		if err != nil {
			return false, backoff.Permanent(err)
		}

		contents, err := io.ReadAll(response.Body)
		if err != nil {
			return false, backoff.Permanent(err)
		}

		if response.StatusCode >= 200 && response.StatusCode <= 299 {
			err := func() error {
				if output != nil {
					if rawBytes, ok := output.(*RawBytes); ok {
						*rawBytes = contents
					} else {
						outputValue := reflect.ValueOf(output)
						if outputValue.Kind() != reflect.Pointer {
							return fmt.Errorf("%w: not a pointer: %T", ErrClientInvalidOutput, output)
						}
						outputValue = outputValue.Elem()

						contentType := getCanonicalContentType(response.Header.Get("Content-Type"))
						switch contentType {
						case "application/json":
							err = json.Unmarshal(contents, output)
							if err != nil {
								return fmt.Errorf("%w: could not deserialize JSON: %w", ErrClientInvalidOutput, err)
							}
						case "application/xml":
							err = xml.Unmarshal(contents, output)
							if err != nil {
								return fmt.Errorf("%w: could not deserialize XML: %w", ErrClientInvalidOutput, err)
							}
						case "text/plain":
							if outputValue.Kind() == reflect.String {
								outputValue.SetString(string(contents))
							} else if outputValue.Type().String() == "[]uint8" {
								outputValue.SetBytes(contents)
							} else {
								return fmt.Errorf("%w: invalid type for content type %s: %T", ErrClientInvalidOutput, contentType, outputValue.Type().String())
							}
						default:
							return fmt.Errorf("%w: unhandled content type: %s", ErrClientInvalidOutput, contentType)
						}
					}
				}

				return nil
			}()
			if err != nil {
				return false, backoff.Permanent(err)
			}
			return true, nil
		}

		// Restore the response body so the custom error handler can parse it.
		response.Body = io.NopCloser(bytes.NewReader(contents))

		// Figure out what error we want to return before handing it off to the custom function.
		//
		// There's a *chance* that the custom function could alter the response to change its error
		// code and then return nil, so we want to compute ours first, just in case.
		err = func() error {
			defaultErr := defaultErrorFunction(response)
			if requestConfig.ErrorFunction != nil {
				// If the user provided a custom error function, then use it.
				err = requestConfig.ErrorFunction(response)
				if err != nil {
					return err
				}
				// For whatever reason, the custom function did not actually provide an error.
				// Return the default error instead.
			}
			return defaultErr
		}()

		slog.LogAttrs(ctx, slog.LevelDebug, fmt.Sprintf("BackoffIsPermanentErrorFunction: %t", requestConfig.BackOffIsPermanentErrorFunction != nil))
		retryCount++
		if requestConfig.BackOffIsPermanentErrorFunction != nil {
			isPermanentError := requestConfig.BackOffIsPermanentErrorFunction(err)
			slog.LogAttrs(ctx, slog.LevelDebug, fmt.Sprintf("BackoffIsPermanentErrorFunction is set.  Error: %v.  Permanent: %t", err, isPermanentError))
			if isPermanentError {
				return false, backoff.Permanent(err)
			}
			return false, err
		}
		return false, backoff.Permanent(err)
	}, requestConfig.BackOffOptions...)
	if err != nil {
		return err
	}
	return nil
}

// DoFull implements the Client interface.
func (c *clientStruct) DoFull(ctx context.Context, input any, output any, options ...Option) error {
	requestInput, err := ParseRequestInput(input)
	if err != nil {
		return err
	}

	var requestOptions []Option
	for name, values := range requestInput.Headers {
		requestOptions = append(requestOptions, OptionHeader(name, values...))
	}
	for name, values := range requestInput.QueryParams {
		requestOptions = append(requestOptions, OptionQuery(name, values...))
	}
	requestOptions = append(requestOptions, options...)

	err = c.Do(ctx, requestInput.Method, requestInput.Path, RawBytes(requestInput.Body), output, requestOptions...)
	if err != nil {
		return err
	}
	return nil
}

package restapiclient

import (
	"context"
)

// Client is a client for a REST API.
//
// The [Client.Do] function is a direct way to make a request.
//
// The [Client.DoFull] function is a convenience function that Does The Right Thing based on the metadata provided in the
// input struct.  See the full documentation in [ParseRequestInput] for more details.
type Client interface {
	// Do a request.
	//
	// The Client Options will be applied first, and then any Options given here will be applied.
	//
	// If `input` is provided, it will be handled according to its type:
	//
	//   - `restapiclient.RawBytes`: it will be sent as-is.
	//   - `url.Values`: it will be serialized as a URL-encoded string.
	//   - Any other type: it will be serialized based on the Content-Type header given to this function.
	//
	// If `output` is provided, it will be handled according to its type:
	//
	//   - `restapiclient.RawBytes`: the contents will be returned as-is.
	//   - Any other type: the contents will be deserialized based on the response Content-Type header from the server.
	//
	// If the HTTP status code is non-2xx, then an httperror.Error will be returned.
	// You can customize the exact error by specifying an ErrorFunction using OptionErrorFunction.
	// This will allow you to parse the response body and return a more specific error.
	//
	// Consider wrapping that custom error in an httperror.Error to make it easier to handle.
	//
	//	httpErr := httperror.ErrorFromStatus(response.StatusCode)
	//	yourErr := ...
	//	return fmt.Errorf("%w: %w", httpErr, yourErr)
	Do(ctx context.Context, method string, path string, input any, output any, options ...Option) error

	// DoFull is a convenience function that Does The Right Thing based on the metadata provided in the
	// input struct.
	//
	// The Client Options will be applied AFTER [ParseRequestInput] has been called.  This expects
	// that the input struct has the appropriate Content-Type header, for example, in order to properly
	// encode the body.
	//
	// See the full documentation in [ParseRequestInput] for more details.
	DoFull(ctx context.Context, input any, output any, options ...Option) error

	// Config returns the fully-realized RequestConfig for the Client.
	Config() RequestConfig

	// WithOptions returns a new Client with the given options already set.
	WithOptions(options ...Option) Client
}

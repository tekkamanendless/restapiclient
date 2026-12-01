package query

import "net/url"

// QueryEncoder is an interface that can be used to encode a value into a URL query string.
type QueryEncoder interface {
	// EncodeValues encodes the value into [url.Values].
	//
	// This will only be used for direct, top-level values.  If the value needs to be included within
	// a slice, then use [fmt.Stringer] to implement the encoding.
	//
	// This method will be called with an EMPTY [url.Values] struct, and it should add the values
	// to the struct using the provided key.  Everything in the [url.Values] struct will be ADDED
	// to the query parameters for the request.
	EncodeValues(key string, v *url.Values) error
}

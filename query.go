package restapiclient

import "net/url"

// QueryEncoder is an interface that can be used to encode a value into a URL query string.
type QueryEncoder interface {
	// EncodeValues encodes the value into [url.Values].
	//
	// This method will be called with an EMPTY [url.Values] struct, and it should add the values
	// to the struct using the provided key.  Any other keys will be ignored.
	EncodeValues(key string, v *url.Values) error
}

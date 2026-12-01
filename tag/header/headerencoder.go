package header

import "net/http"

// HeaderEncoder is an interface that can be used to encode a value into an HTTP header string.
type HeaderEncoder interface {
	// EncodeHeaders encodes the value into [http.Header].
	//
	// This method will be called with an EMPTY [http.Header] struct, and it should add the values
	// to the struct using the provided key.  Everything in the [http.Header] struct will be ADDED
	// to the headers for the request.
	EncodeHeaders(name string, v *http.Header) error
}

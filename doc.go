// package restapiclient provides a client for making HTTP requests to REST APIs.
//
// The [Client] is geared toward JSON REST APIs, but it can be used to
// make any HTTP request.
//
// It has built-in support for making retries with exponential backoff using the
// [github.com/cenkalti/backoff/v5] package.
//
// In addition to being able to make requests using [Client.Do], there is a mechanism
// to model full request inputs using a struct and using [Client.DoFull].  This is
// very useful when working with REST APIs with many query parameters or path variables.
package restapiclient

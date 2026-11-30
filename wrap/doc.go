// package wrap provides a mechanism to model full request inputs using a struct.
//
// The structure here is analogous to what [github.com/tekkamanendless/restfulwrapper] uses
// on the server side.
//
// The goal is to provide a way to model a REST API's full input (URL, method, query parameters,
// path variables, HTTP headers, and body) using a struct.  This way, the amount of work that
// you need to do to make a request is minimal; it's primarily declarative.
//
// See [ParseRequestInput] for more details about how to tag the struct fields.
package wrap

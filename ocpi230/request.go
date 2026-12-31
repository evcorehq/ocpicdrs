package ocpi230

import (
	"encoding/json"

	types "github.com/evcorehq/ocpi230types"
)

// Request is a request of the CDRs module. The types of this package
// implement it.
type Request interface {
	// Method returns the HTTP method, such as "GET".
	Method() string
	// URL returns the URL of the request. The endpoint is the URL of the
	// CDRs module in the version details of the other platform.
	//
	// A [GetCDR] does not use the endpoint: it has its own URL.
	//
	// It returns a [*types.ValidationError] if the endpoint was never set, or
	// if it has a parameter of the query that the request has too.
	URL(endpoint types.URL) (string, error)
	// Body returns the JSON of the body, or nil if the request has none. For a
	// request that was received, it is the JSON as received.
	Body() json.RawMessage

	// sealed keeps the list of types closed, so a type switch can be complete.
	sealed()
}

var (
	_ Request = (*GetCDR)(nil)
	_ Request = (*GetList)(nil)
	_ Request = (*PostCDR)(nil)
)

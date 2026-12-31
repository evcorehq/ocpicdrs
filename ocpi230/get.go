package ocpi230

import (
	"encoding/json"
	"net/http"

	"github.com/evcorehq/ocpi230http/request"
	types "github.com/evcorehq/ocpi230types"
)

const (
	getSection   = "CDRs, Receiver Interface, GET Method"
	locationName = "Location"
	urlType      = "URL"
)

// GetCDR is the request of a CPO for a CDR that it posted to an eMSP, on the
// Receiver Interface.
//
// Its URL is the one that the eMSP gave in the header Location of its answer to
// the [PostCDR]: "No structure defined. This is open to the eMSP to define".
//
// Spec: OCPI 2.3.0 Edition 2, CDRs, Receiver Interface, GET Method.
type GetCDR struct {
	location types.URL
}

// NewGetCDR creates a [GetCDR] for the URL in the header Location. It returns a
// [*types.ValidationError] that wraps [types.ErrEmptyValue] if location is
// empty.
func NewGetCDR(location types.URL) (GetCDR, error) {
	err := request.Require(getSection, request.Parameter{
		Name: locationName, Type: urlType, Value: location.Value(),
	})
	if err != nil {
		return GetCDR{}, err
	}

	return GetCDR{location: location}, nil
}

// Method returns "GET".
func (GetCDR) Method() string { return http.MethodGet }

// Location returns the URL that the eMSP gave.
func (g GetCDR) Location() types.URL { return g.location }

// URL returns the URL that the eMSP gave, as it is. It does not use the
// endpoint. It returns an error only for a GetCDR that [NewGetCDR] did not
// create.
func (g GetCDR) URL(_ types.URL) (string, error) {
	created, err := NewGetCDR(g.location)

	return created.location.Value(), err
}

// Body returns nil: a GET request has no body.
func (GetCDR) Body() json.RawMessage { return nil }

func (GetCDR) sealed() {}

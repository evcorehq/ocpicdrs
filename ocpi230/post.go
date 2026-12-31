package ocpi230

import (
	"encoding/json"
	"net/http"
	"slices"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230http/request"
	types "github.com/evcorehq/ocpi230types"
)

// PostCDR is the request of a CPO that "Creates a new CDR" in the eMSP's
// system, on the Receiver Interface.
//
// The answer of the eMSP has the header Location, with the "URL to the newly
// created CDR in the eMSP's system". [NewGetCDR] takes that URL. A CDR "cannot
// be changed or replaced once sent": to correct one, a CPO posts a Credit CDR.
//
// Spec: OCPI 2.3.0 Edition 2, CDRs, Receiver Interface, POST Method.
type PostCDR struct {
	object ocpi230http.Decoded[types.CDR]
	body   json.RawMessage
}

// NewPostCDR creates a [PostCDR]. It returns the errors of ocpi230http.Encode
// for the CDR, such as those of a CDR that was never set.
func NewPostCDR(cdr types.CDR) (PostCDR, error) {
	body, err := ocpi230http.Encode(cdr)
	if err != nil {
		return PostCDR{}, err
	}

	return PostCDR{
		object: ocpi230http.Decoded[types.CDR]{Value: cdr, Unknown: nil},
		body:   body,
	}, nil
}

// Method returns "POST".
func (PostCDR) Method() string { return http.MethodPost }

// CDR returns the CDR in the body.
func (p PostCDR) CDR() types.CDR { return p.object.Value }

// Unknown returns the fields of a received body that the spec does not name.
func (p PostCDR) Unknown() []ocpi230http.UnknownField {
	return request.CloneUnknown(p.object.Unknown)
}

// URL returns the URL of the request, which is the endpoint. See [Request].
func (PostCDR) URL(endpoint types.URL) (string, error) {
	return request.URL(endpoint, nil, nil)
}

// Body returns the JSON of the CDR. For a request that was received, it is the
// JSON as received.
func (p PostCDR) Body() json.RawMessage { return slices.Clone(p.body) }

func (PostCDR) sealed() {}

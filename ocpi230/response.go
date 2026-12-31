package ocpi230

import (
	"net/http"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230http/message"
	"github.com/evcorehq/ocpi230http/request"
	types "github.com/evcorehq/ocpi230types"
)

const postSection = "CDRs, Receiver Interface, POST Method"

// PostCDRResponseFields holds the fields of the response to a [PostCDR]. Each
// one is required.
type PostCDRResponseFields struct {
	// Headers holds the message IDs and the parties. Reply of the headers of
	// the request gives them.
	Headers message.Headers
	// Location is Location: "URL to the newly created CDR in the eMSP's system,
	// can be used by the CPO system to perform a GET on the same CDR."
	Location types.URL
	// Timestamp is the time of the response.
	Timestamp types.DateTime
}

// NewPostCDRResponse creates the response to a [PostCDR] that the eMSP stored,
// with the HTTP status 201, the OCPI status 1000 and the header Location.
//
// It returns a [*types.ValidationError] that wraps [types.ErrEmptyValue] if
// Location is empty. The Write method of the response checks the rest.
//
// Spec: OCPI 2.3.0 Edition 2, CDRs, Receiver Interface, POST Method, Response
// Headers.
func NewPostCDRResponse(
	fields PostCDRResponseFields,
) (message.Response, error) {
	err := requireLocation(fields.Location)
	if err != nil {
		return message.Response{}, err
	}

	return message.Response{
		HTTPStatus: http.StatusCreated,
		Headers:    fields.Headers,
		Page: ocpi230http.PageResponse{
			Next: nil, TotalCount: nil, Limit: nil,
		},
		Location: &fields.Location,
		Body: ocpi230http.Response{
			Data: nil, StatusCode: ocpi230http.StatusCodeSuccess,
			StatusMessage: nil, Timestamp: fields.Timestamp, Unknown: nil,
		},
	}, nil
}

// LocationIn returns the URL of the new CDR in the response to a [PostCDR].
// [NewGetCDR] takes it.
//
// It returns [message.ErrNoSuccess] if the response does not report success. If
// the eMSP left out the URL, it returns a [*types.ValidationError] that wraps
// [types.ErrEmptyValue]. The eMSP has the CDR then, so do not send it again.
//
// Spec: OCPI 2.3.0 Edition 2, CDRs, Receiver Interface, POST Method, Response
// Headers.
func LocationIn(response message.Response) (types.URL, error) {
	err := response.CheckSuccess()
	if err != nil {
		return types.URL{}, err
	}

	var location types.URL
	if response.Location != nil {
		location = *response.Location
	}

	return location, requireLocation(location)
}

// requireLocation returns an error if the header Location is empty.
func requireLocation(location types.URL) error {
	return request.Require(postSection, request.Parameter{
		Name: locationName, Type: urlType, Value: location.Value(),
	})
}

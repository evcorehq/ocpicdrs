package ocpi230

import (
	"encoding/json"
	"net/http"
	"net/url"
	"slices"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230http/request"
	types "github.com/evcorehq/ocpi230types"
)

// noSegments is the number of segments of the path of a list, and of the
// request that creates a CDR.
const noSegments = 0

// ParseSender reads a request to the Sender Interface, which is always a
// [GetList].
//
// The path is the escaped part of the URL after the endpoint URL, as in
// url.URL.EscapedPath. For the list it is empty or "/". The query is that of
// the URL.
//
// It returns an error that wraps:
//   - [ocpi230http.ErrUnknownRequest] if the path is not that of the list.
//   - [ocpi230http.ErrMethodNotAllowed] if the method is not GET.
//
// For any other fault it returns an error that joins one
// *types.ValidationError for each parameter that is wrong.
//
// Spec: OCPI 2.3.0 Edition 2, CDRs, Sender Interface.
func ParseSender(method, path string, query url.Values) (GetList, error) {
	if len(request.Segments(path)) != noSegments {
		return GetList{}, ocpi230http.ErrUnknownRequest
	}

	if method != http.MethodGet {
		return GetList{}, ocpi230http.ErrMethodNotAllowed
	}

	page, err := ocpi230http.ParsePageRequest(query)
	if err != nil {
		return GetList{}, err
	}

	return NewGetList(page), nil
}

// ParseReceiver reads a request to the Receiver Interface that creates a CDR: a
// [PostCDR].
//
// The path is the escaped part of the URL after the endpoint URL, as in
// url.URL.EscapedPath. For this request it is empty or "/".
//
// It does not read a [GetCDR]. The eMSP defines the URL of each CDR, and only
// the eMSP can tell which CDR a URL names. So answer a GET for such a URL
// before you call ParseReceiver.
//
// It returns an error that wraps:
//   - [ocpi230http.ErrMethodNotAllowed] if the method is not GET or POST.
//   - [ocpi230http.ErrUnknownRequest] if the method is GET, or if the path
//     is not that of the endpoint.
//   - [ocpi230http.ErrInvalidJSON] if the body is not valid JSON.
//
// For any other fault it returns an error that joins one
// *types.ValidationError for each field that is wrong.
//
// Spec: OCPI 2.3.0 Edition 2, CDRs, Receiver Interface.
func ParseReceiver(
	method, path string, body json.RawMessage,
) (PostCDR, error) {
	if method != http.MethodGet && method != http.MethodPost {
		return PostCDR{}, ocpi230http.ErrMethodNotAllowed
	}

	if method == http.MethodGet || len(request.Segments(path)) != noSegments {
		return PostCDR{}, ocpi230http.ErrUnknownRequest
	}

	object, err := ocpi230http.Decode[types.CDR](body)
	if err != nil {
		return PostCDR{}, err
	}

	return PostCDR{object: object, body: slices.Clone(body)}, nil
}

//go:build !functional && !integration

package ocpi230_test

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/evcorehq/ocpi230http"
	types "github.com/evcorehq/ocpi230types"
	"github.com/evcorehq/ocpicdrs/ocpi230"
)

const (
	cdrJSON = `{"country_code":"BE","party_id":"BEC","id":"12345",` +
		`"start_date_time":"2024-12-05T17:39:09Z",` +
		`"end_date_time":"2024-12-05T19:37:32Z",` +
		`"cdr_token":{"country_code":"DE","party_id":"TNM",` +
		`"uid":"012345678","type":"RFID","contract_id":"DE8ACC12E46L89"},` +
		`"auth_method":"WHITELIST","cdr_location":{"id":"LOC1",` +
		`"address":"F.Rooseveltlaan 3A","city":"Gent","country":"BEL",` +
		`"coordinates":{"latitude":"3.729944","longitude":"51.047599"},` +
		`"evse_uid":"3256","evse_id":"BE*BEC*E041503003",` +
		`"connector_id":"1","connector_standard":"IEC_62196_T2",` +
		`"connector_format":"SOCKET","connector_power_type":"AC_1_PHASE"},` +
		`"currency":"EUR","charging_periods":[{` +
		`"start_date_time":"2024-12-05T17:39:09Z",` +
		`"dimensions":[{"type":"TIME","volume":1.973}]}],` +
		`"total_cost":{"before_taxes":4.00},"total_energy":15.342,` +
		`"total_time":1.973,"last_updated":"2024-12-05T20:02:13Z"}`

	once = 1
)

// newCDR returns the CDR in text.
func newCDR(tb testing.TB, text string) types.CDR {
	tb.Helper()

	return must[ocpi230http.Decoded[types.CDR]](tb)(
		ocpi230http.Decode[types.CDR](json.RawMessage(text)),
	).Value
}

// checkReceived checks that ParseReceiver reads want from path.
func checkReceived(t *testing.T, want ocpi230.PostCDR, path string) {
	t.Helper()

	got, err := ocpi230.ParseReceiver(want.Method(), path, want.Body())
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, %v, want %v", got, err, want)
	}
}

func TestPostCDR_RoundTrips(t *testing.T) {
	t.Parallel()

	sent := must[ocpi230.PostCDR](t)(ocpi230.NewPostCDR(newCDR(t, cdrJSON)))
	checkRequest(t, sent, http.MethodPost, "", string(sent.Body()))
	checkReceived(t, sent, "")
	checkReceived(t, sent, slash)

	if !reflect.DeepEqual(
		newCDR(t, string(sent.Body())), newCDR(t, cdrJSON),
	) {
		t.Errorf("got %s", sent.Body())
	}
}

func TestPostCDR_KeepsTheReceivedBody(t *testing.T) {
	t.Parallel()

	body := strings.Replace(cdrJSON, `{`, `{ "vendor": 1, `, once)

	got := must[ocpi230.PostCDR](t)(
		ocpi230.ParseReceiver(http.MethodPost, slash, []byte(body)),
	)
	checkRequest(t, got, http.MethodPost, "", body)

	if !reflect.DeepEqual(got.CDR(), newCDR(t, cdrJSON)) {
		t.Errorf("got %v", got)
	}

	checkUnknownCopied(t, got.Unknown)
}

// checkUnknownCopied fails the test unless a request returns the one unknown
// field vendor, and keeps it when a caller changes the result.
func checkUnknownCopied(
	t *testing.T, unknown func() []ocpi230http.UnknownField,
) {
	t.Helper()

	const twice = 2

	want := []ocpi230http.UnknownField{
		{Path: "vendor", Value: json.RawMessage("1")},
	}

	for range twice {
		got := unknown()
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %v, want %v", got, want)
		}

		for _, field := range got {
			clear(field.Value)
		}
	}
}

func TestNewPostCDR_NeedsAValidCDR(t *testing.T) {
	t.Parallel()

	got, err := ocpi230.NewPostCDR(types.CDR{})
	checkRefused(t, got, err, types.ErrEmptyValue)
}

// The URL is not that of the endpoint, and nothing in it changes.
func TestGetCDR_UsesTheGivenURL(t *testing.T) {
	t.Parallel()

	const given = "https://cdr.server.com/get//?b=%2f&a=1#part"

	location := must[types.URL](t)(types.NewURL(given))
	sent := must[ocpi230.GetCDR](t)(ocpi230.NewGetCDR(location))

	text, err := sent.URL(must[types.URL](t)(types.NewURL(endpoint)))
	if err != nil || text != given {
		t.Errorf("got the URL %s, %v, want %s", text, err, given)
	}

	if sent.Method() != http.MethodGet || sent.Body() != nil ||
		sent.Location() != location {
		t.Errorf("got %v", sent)
	}
}

func TestGetCDR_NeedsAURL(t *testing.T) {
	t.Parallel()

	const locationName = "Location"

	var (
		location types.URL
		request  ocpi230.GetCDR
	)

	_, err := ocpi230.NewGetCDR(location)
	checkFaults(t, err, types.ErrEmptyValue, locationName)

	_, err = request.URL(must[types.URL](t)(types.NewURL(endpoint)))
	checkFaults(t, err, types.ErrEmptyValue, locationName)
}

func TestParseReceiver_RefusesOtherRequests(t *testing.T) {
	t.Parallel()

	const cdrPath = "/1234"

	for _, test := range []struct {
		method, path string
		want         error
	}{
		{http.MethodGet, cdrPath, ocpi230http.ErrUnknownRequest},
		{http.MethodGet, "", ocpi230http.ErrUnknownRequest},
		{http.MethodPost, cdrPath, ocpi230http.ErrUnknownRequest},
		{http.MethodPut, cdrPath, ocpi230http.ErrMethodNotAllowed},
		{http.MethodPatch, cdrPath, ocpi230http.ErrMethodNotAllowed},
		{http.MethodDelete, "", ocpi230http.ErrMethodNotAllowed},
		{http.MethodPost, "", ocpi230http.ErrInvalidJSON},
	} {
		got, err := ocpi230.ParseReceiver(test.method, test.path, nil)
		checkRefused(t, got, err, test.want)
	}
}

func FuzzParseReceiver(f *testing.F) {
	f.Add(http.MethodPost, "", cdrJSON)
	f.Add(http.MethodPost, slash, `{"id":null}`)
	f.Add(http.MethodGet, "/1234", "")

	f.Fuzz(func(t *testing.T, method, path, body string) {
		got, err := ocpi230.ParseReceiver(method, path, []byte(body))
		if err != nil {
			checkListed(t, got, err)

			return
		}

		checkRequest(t, got, http.MethodPost, "", body)
		checkReceived(t, got, "")
	})
}

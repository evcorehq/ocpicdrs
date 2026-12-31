//go:build !functional && !integration

package ocpi230_test

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"github.com/evcorehq/ocpi230http"
	types "github.com/evcorehq/ocpi230types"
	"github.com/evcorehq/ocpicdrs/ocpi230"
)

const (
	// noOffset asks for the first page.
	noOffset = 0
	pageSize = 100
)

// An eMSP asks a CPO for all its CDRs, 100 at a time.
func ExampleNewGetList() {
	endpoint, _ := types.NewURL("https://www.server.com/ocpi/2.3.0/cdrs")
	limit := pageSize

	page, _ := ocpi230http.NewPageRequest(ocpi230http.PageRequestFields{
		DateFrom: nil, DateTo: nil, Offset: noOffset, Limit: &limit,
	})
	request := ocpi230.NewGetList(page)

	address, err := request.URL(endpoint)
	fmt.Println(request.Method(), address, err)
	// Output:
	// GET https://www.server.com/ocpi/2.3.0/cdrs?limit=100 <nil>
}

// A CPO reads a request. The path is the part of the URL after its own endpoint
// URL.
func ExampleParseSender() {
	request, err := ocpi230.ParseSender(
		http.MethodGet, "/", url.Values{"offset": {"50"}},
	)
	fmt.Println(request.Page().Offset(), err)
	// Output:
	// 50 <nil>
}

// A CPO asks an eMSP for a CDR that it posted before. The URL is the one that
// the eMSP gave in the header Location of its answer.
func ExampleNewGetCDR() {
	endpoint, _ := types.NewURL("https://www.server.com/ocpi/2.3.0/cdrs")
	location, _ := types.NewURL("https://www.server.com/ocpi/2.3.0/cdrs/1234")

	request, err := ocpi230.NewGetCDR(location)
	if err != nil {
		fmt.Println(err)

		return
	}

	address, err := request.URL(endpoint)
	fmt.Println(request.Method(), address, err)
	// Output:
	// GET https://www.server.com/ocpi/2.3.0/cdrs/1234 <nil>
}

// An eMSP reads the CDR that a CPO sends, and a CPO sends one to an eMSP. The
// URL of the request is the endpoint URL.
func ExampleNewPostCDR() {
	endpoint, _ := types.NewURL("https://www.server.com/ocpi/2.3.0/cdrs")

	received, err := ocpi230.ParseReceiver(http.MethodPost, "", []byte(`{
		"country_code": "BE", "party_id": "BEC", "id": "12345",
		"start_date_time": "2024-12-05T17:39:09Z",
		"end_date_time": "2024-12-05T19:37:32Z",
		"cdr_token": {
			"country_code": "DE", "party_id": "TNM", "uid": "012345678",
			"type": "RFID", "contract_id": "DE8ACC12E46L89"
		},
		"auth_method": "WHITELIST",
		"cdr_location": {
			"id": "LOC1", "address": "F.Rooseveltlaan 3A", "city": "Gent",
			"country": "BEL",
			"coordinates": {"latitude": "3.729944", "longitude": "51.047599"},
			"evse_uid": "3256", "evse_id": "BE*BEC*E041503003",
			"connector_id": "1", "connector_standard": "IEC_62196_T2",
			"connector_format": "SOCKET", "connector_power_type": "AC_1_PHASE"
		},
		"currency": "EUR",
		"charging_periods": [{
			"start_date_time": "2024-12-05T17:39:09Z",
			"dimensions": [{"type": "TIME", "volume": 1.973}]
		}],
		"total_cost": {"before_taxes": 4.00},
		"total_energy": 15.342, "total_time": 1.973,
		"last_updated": "2024-12-05T20:02:13Z"
	}`))
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(received.CDR().Id(), received.CDR().TotalEnergy())

	sent, err := ocpi230.NewPostCDR(received.CDR())
	if err != nil {
		fmt.Println(err)

		return
	}

	address, err := sent.URL(endpoint)
	fmt.Println(sent.Method(), address, err)
	// Output:
	// 12345 15.342
	// POST https://www.server.com/ocpi/2.3.0/cdrs <nil>
}

// The URL of a GET is one that the eMSP defined, so the eMSP reads it itself.
func ExampleParseReceiver() {
	_, err := ocpi230.ParseReceiver(http.MethodGet, "/1234", nil)
	fmt.Println(errors.Is(err, ocpi230http.ErrUnknownRequest))

	_, err = ocpi230.ParseReceiver(http.MethodPut, "/1234", nil)
	fmt.Println(errors.Is(err, ocpi230http.ErrMethodNotAllowed))
	// Output:
	// true
	// true
}

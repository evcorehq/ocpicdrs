//go:build !unit && !integration

package ocpi230_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/evcorehq/ocpi230http"
	"github.com/evcorehq/ocpi230http/message"
	types "github.com/evcorehq/ocpi230types"
	"github.com/evcorehq/ocpicdrs/ocpi230"
)

// An eMSP answers the POST of a CDR with the URL of the new CDR. The CPO reads
// the answer, and can use the URL to get the CDR.
func ExampleNewPostCDRResponse() {
	timestamp, _ := types.NewDateTime("2024-12-05T20:02:13Z")
	location, _ := types.NewURL("https://www.server.com/ocpi/emsp/cdrs/1234")
	ids, _ := ocpi230http.NewMessageIDs(ocpi230http.MessageIDsFields{
		RequestId: "request-1", CorrelationId: "correlation-1",
	})
	sent := message.Headers{
		IDs: ids, Routing: ocpi230http.Routing{To: nil, From: nil},
	}

	answer, err := ocpi230.NewPostCDRResponse(ocpi230.PostCDRResponseFields{
		Headers: sent.Reply(), Location: location, Timestamp: timestamp,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	recorder := httptest.NewRecorder()

	err = answer.Write(recorder)
	if err != nil {
		fmt.Println(err)

		return
	}

	response, err := message.ReadResponse(recorder.Result(), sent)
	if err != nil {
		fmt.Println(err)

		return
	}

	created, err := ocpi230.LocationIn(response)
	if err != nil {
		fmt.Println(err)

		return
	}

	get, err := ocpi230.NewGetCDR(created)
	fmt.Println(response.HTTPStatus, get.Method(), get.Location(), err)
	// Output:
	// 201 GET https://www.server.com/ocpi/emsp/cdrs/1234 <nil>
}

// An eMSP reads the requests of a CPO. http.StripPrefix removes the path of the
// endpoint URL.
func ExampleReadReceiverRequest() {
	handler := http.StripPrefix("/ocpi/2.3.0/cdrs", http.HandlerFunc(
		func(_ http.ResponseWriter, received *http.Request) {
			_, err := ocpi230.ReadReceiverRequest(received)
			fmt.Println(err)
		},
	))

	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(
		context.Background(), http.MethodPut, "/ocpi/2.3.0/cdrs", nil,
	))
	// Output:
	// the interface does not define this method for the path
}

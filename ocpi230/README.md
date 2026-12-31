# ocpi230

```go
import "github.com/evcorehq/ocpicdrs/ocpi230"
```

Package ocpi230 has the requests of the CDRs module of OCPI 2.3.0 Edition 2:
their method, URL, parameters and body. With the package message of ocpi230http
it reads and writes complete HTTP messages.

It opens no connection. Use it with any HTTP client or server.

The package reference also explains:

- [Sending a request](https://pkg.go.dev/github.com/evcorehq/ocpicdrs/ocpi230#hdr-Sending_a_request)
- [Receiving a request](https://pkg.go.dev/github.com/evcorehq/ocpicdrs/ocpi230#hdr-Receiving_a_request)
- [Responses](https://pkg.go.dev/github.com/evcorehq/ocpicdrs/ocpi230#hdr-Responses)
- [The URL of a CDR](https://pkg.go.dev/github.com/evcorehq/ocpicdrs/ocpi230#hdr-The_URL_of_a_CDR)
- [Errors](https://pkg.go.dev/github.com/evcorehq/ocpicdrs/ocpi230#hdr-Errors)

## Example

An eMSP answers the POST of a CDR with the URL of the new CDR. The CPO reads the
answer, and can use the URL to get the CDR.

```go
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
```

Output:

```text
201 GET https://www.server.com/ocpi/emsp/cdrs/1234 <nil>
```

## PostCDRResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Headers` | `message.Headers` | Headers holds the message IDs and the parties. Reply of the headers of the request gives them. |
| `Location` | `types.URL` | Location is Location: "URL to the newly created CDR in the eMSP's system, can be used by the CPO system to perform a GET on the same CDR." |
| `Timestamp` | `types.DateTime` | Timestamp is the time of the response. |

## Reference

| Name | What it is |
| --- | --- |
| [`LocationIn`](https://pkg.go.dev/github.com/evcorehq/ocpicdrs/ocpi230#LocationIn) | LocationIn returns the URL of the new CDR in the response to a PostCDR. |
| [`NewPostCDRResponse`](https://pkg.go.dev/github.com/evcorehq/ocpicdrs/ocpi230#NewPostCDRResponse) | NewPostCDRResponse creates the response to a PostCDR that the eMSP stored, with the HTTP status 201, the OCPI status 1000 and the header Location. |
| [`GetCDR`](https://pkg.go.dev/github.com/evcorehq/ocpicdrs/ocpi230#GetCDR) | GetCDR is the request of a CPO for a CDR that it posted to an eMSP, on the Receiver Interface. |
| [`NewGetCDR`](https://pkg.go.dev/github.com/evcorehq/ocpicdrs/ocpi230#NewGetCDR) | NewGetCDR creates a GetCDR for the URL in the header Location. |
| [`GetList`](https://pkg.go.dev/github.com/evcorehq/ocpicdrs/ocpi230#GetList) | GetList is the request for a page of the CDRs of a CPO, on the Sender Interface. |
| [`NewGetList`](https://pkg.go.dev/github.com/evcorehq/ocpicdrs/ocpi230#NewGetList) | NewGetList creates a GetList. |
| [`ParseSender`](https://pkg.go.dev/github.com/evcorehq/ocpicdrs/ocpi230#ParseSender) | ParseSender reads a request to the Sender Interface, which is always a GetList. |
| [`ReadSenderRequest`](https://pkg.go.dev/github.com/evcorehq/ocpicdrs/ocpi230#ReadSenderRequest) | ReadSenderRequest reads an HTTP request to the Sender Interface with ParseSender. |
| [`PostCDR`](https://pkg.go.dev/github.com/evcorehq/ocpicdrs/ocpi230#PostCDR) | PostCDR is the request of a CPO that "Creates a new CDR" in the eMSP's system, on the Receiver Interface. |
| [`NewPostCDR`](https://pkg.go.dev/github.com/evcorehq/ocpicdrs/ocpi230#NewPostCDR) | NewPostCDR creates a PostCDR. |
| [`ParseReceiver`](https://pkg.go.dev/github.com/evcorehq/ocpicdrs/ocpi230#ParseReceiver) | ParseReceiver reads a request to the Receiver Interface that creates a CDR: a PostCDR. |
| [`ReadReceiverRequest`](https://pkg.go.dev/github.com/evcorehq/ocpicdrs/ocpi230#ReadReceiverRequest) | ReadReceiverRequest reads an HTTP request to the Receiver Interface with ParseReceiver. |
| [`PostCDRResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpicdrs/ocpi230#PostCDRResponseFields) | PostCDRResponseFields holds the fields of the response to a PostCDR. |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpicdrs/ocpi230#Request) | Request is a request of the CDRs module. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpicdrs/ocpi230).
This package is part of [`ocpicdrs`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

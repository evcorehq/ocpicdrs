// Package ocpi230 has the requests of the CDRs module of OCPI 2.3.0 Edition 2:
// their method, URL, parameters and body. With the package message of
// ocpi230http it reads and writes complete HTTP messages.
//
// It opens no connection. Use it with any HTTP client or server.
//
// # Sending a request
//
// Create a request, for example with [NewPostCDR]. message.NewRequest joins it
// with the endpoint URL, from the version details of the other platform, the
// credentials token and the headers. Send the result with any http.Client.
//
// # Receiving a request
//
// [ReadSenderRequest] reads an HTTP request to the Sender Interface, and
// [ReadReceiverRequest] one to the Receiver Interface. The eMSP defines the URL
// of each CDR, so it reads a GET for one itself.
//
// Before that, check the token of ocpi230http.ParseAuthorization, and read the
// headers with message.ParseHeaders. They are separate, because each fault
// needs another answer.
//
// [ParseSender] and [ParseReceiver] do the same for a program that has the
// method, the path, the query and the body, but no http.Request.
//
// # Responses
//
// The package message creates and reads the responses. Their data is:
//   - for a [GetList], a page of CDRs: message.NewListResponse and
//     message.ListIn, with types.CDR.
//   - for a [PostCDR], none, but the header Location with the URL of the new
//     CDR: [NewPostCDRResponse] and [LocationIn].
//   - for a [GetCDR], the CDR: message.NewObjectResponse and message.ObjectIn,
//     with types.CDR.
//
// # The URL of a CDR
//
// The answer to a [PostCDR] has the header Location, with the URL of the new
// CDR. [NewGetCDR] takes that URL and uses it as it is.
//
// # Errors
//
// A path or a method that the interface does not define gives
// ocpi230http.ErrUnknownRequest or ocpi230http.ErrMethodNotAllowed.
// A body that is not valid JSON gives ocpi230http.ErrInvalidJSON. Every other
// fault gives a *types.ValidationError, and all faults come back at once.
//
// [ReadReceiverRequest] also returns the error of a body that it cannot read,
// such as an *http.MaxBytesError. That error comes alone, because without the
// body nothing else is checked.
//
// [LocationIn] also returns message.ErrNoSuccess, for a response that does not
// report success.
package ocpi230

//go:build !unit && !integration

package ocpi230_test

import (
	"bytes"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	types "github.com/evcorehq/ocpi230types"
	"github.com/evcorehq/ocpicdrs/ocpi230"
)

const (
	allExamples = -1
	moduleName  = "/cdrs"
	cdrExample  = "examples/cdr_example.json"
)

// TestSpecURLs reads every example URL of the Sender Interface in the CDRs
// chapter and builds the same URL again.
func TestSpecURLs(t *testing.T) {
	t.Parallel()

	const (
		lists    = 4
		urlGroup = 1
	)

	sender, _, found := strings.Cut(
		string(readSpec(t, "mod_cdrs.asciidoc")),
		"\n==== Receiver Interface\n",
	)
	if !found {
		t.Fatal("the chapter has no Receiver Interface")
	}

	examples := regexp.MustCompile("`\\+(https://.*)\\+`").
		FindAllStringSubmatch(sender, allExamples)
	if len(examples) != lists {
		t.Errorf("got %d examples, want %d", len(examples), lists)
	}

	for _, example := range examples {
		checkURL(t, example[urlGroup])
	}
}

// checkURL reads the example URL in text and builds it again. The parameters
// can be in another order, each date gets a "Z", and a "/" at the end of the
// path is not kept.
func checkURL(t *testing.T, text string) {
	t.Helper()

	want, err := url.Parse(text)
	if err != nil {
		t.Fatal(err)
	}

	_, path, _ := strings.Cut(want.EscapedPath(), moduleName)

	got, err := ocpi230.ParseSender(http.MethodGet, path, want.Query())
	if err != nil {
		t.Fatalf("%s: %v", text, err)
	}

	before, _, _ := strings.Cut(text, moduleName)

	endpoint, err := types.NewURL(before + moduleName)
	if err != nil {
		t.Fatal(err)
	}

	expected := endpoint.Value() + "?" + withZone(want.Query()).Encode()

	built, err := got.URL(endpoint)
	if err != nil || built != expected {
		t.Errorf("got %s, %v, want %s", built, err, expected)
	}
}

// withZone returns query with a "Z" at the end of each date.
func withZone(query url.Values) url.Values {
	for _, name := range []string{"date_from", "date_to"} {
		if query.Has(name) {
			query.Set(name, query.Get(name)+"Z")
		}
	}

	return query
}

// TestSpecReceiverURLs builds the URLs of the Receiver Interface: that of the
// POST, which is the endpoint URL, and those that an eMSP gave for a CDR.
func TestSpecReceiverURLs(t *testing.T) {
	t.Parallel()

	const (
		urlGroup = 1
		urls     = 3
	)

	_, receiver, _ := strings.Cut(
		string(readSpec(t, "mod_cdrs.asciidoc")),
		"\n==== Receiver Interface\n",
	)

	examples := regexp.MustCompile("`\\+(https://.*/cdrs/.*)\\+`").
		FindAllStringSubmatch(receiver, allExamples)
	if len(examples) != urls {
		t.Errorf("got %d examples, want %d", len(examples), urls)
	}

	for _, example := range examples {
		checkReceiverURL(t, example[urlGroup])
	}
}

// checkReceiverURL checks that text is the URL of a POST to the endpoint text,
// and of a GET of the CDR there.
func checkReceiverURL(t *testing.T, text string) {
	t.Helper()

	address, err := types.NewURL(text)
	if err != nil {
		t.Fatal(err)
	}

	get, err := ocpi230.NewGetCDR(address)
	if err != nil {
		t.Fatal(err)
	}

	for _, request := range []ocpi230.Request{ocpi230.PostCDR{}, get} {
		built, err := request.URL(address)
		if err != nil || built != text {
			t.Errorf("got %s, %v, want %s", built, err, text)
		}
	}
}

// TestSpecCDR reads the example of a CDR. Its Tariff has no tax_included, which
// is required. With one, the CDR is valid.
func TestSpecCDR(t *testing.T) {
	t.Parallel()

	_, err := ocpi230.ParseReceiver(
		http.MethodPost, "", readSpec(t, cdrExample),
	)

	if !slices.EqualFunc(
		types.ValidationErrors(err), []string{"tariffs[0].tax_included"},
		func(fault *types.ValidationError, field string) bool {
			return fault.Field == field
		},
	) {
		t.Errorf("got %v, want only a fault of tax_included", err)
	}

	body := readCDR(t)

	got, err := ocpi230.ParseReceiver(http.MethodPost, "", body)
	if err != nil || !bytes.Equal(got.Body(), body) {
		t.Errorf("got %s, %v", got.Body(), err)
	}
}

// readSpec returns a file of the spec.
func readSpec(t *testing.T, name string) []byte {
	t.Helper()

	content, err := fs.ReadFile(os.DirFS("testdata/spec"), name)
	if err != nil {
		t.Fatal(err)
	}

	return content
}

// readCDR returns the example of a CDR, with the field that it lacks.
func readCDR(t *testing.T) []byte {
	t.Helper()

	const once = 1

	return bytes.Replace(
		readSpec(t, cdrExample), []byte(`"tariffs": [{`),
		[]byte(`"tariffs": [{"tax_included": "NO",`), once,
	)
}

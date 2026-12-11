package httpadapter

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	contracts "github.com/Armur-Ai/armur-contracts"
	"github.com/Armur-Ai/armur-contracts/adapter/inproc"
)

func newServer(t *testing.T) string {
	t.Helper()
	store := inproc.New(contracts.NSHayagriva, "DiscoveryBundle")
	srv := httptest.NewServer(Handler(store))
	t.Cleanup(srv.Close)
	return srv.URL
}

// The contract requires identical error semantics across transports: an
// unsupported kind must surface as contracts.ErrUnsupportedKind even after a
// round-trip through HTTP (422 on the wire).
func TestHTTPUnsupportedKindMapsToSentinel(t *testing.T) {
	c := NewClient(newServer(t))
	env, _ := contracts.NewEnvelope(contracts.NSHayagriva,
		contracts.Producer{Product: "x"}, "CodeAnalysisBundle", struct{}{})
	if _, err := c.Submit(context.Background(), env); err != contracts.ErrUnsupportedKind {
		t.Fatalf("want ErrUnsupportedKind across HTTP, got %v", err)
	}
}

// A missing ref must surface as ErrAbsentPeer (404 on the wire).
func TestHTTPAbsentRefMapsToSentinel(t *testing.T) {
	c := NewClient(newServer(t))
	if _, err := c.Fetch(context.Background(), contracts.JobRef("nope")); err != contracts.ErrAbsentPeer {
		t.Fatalf("want ErrAbsentPeer across HTTP, got %v", err)
	}
}

// A malformed request body is a 400 and must not be mistaken for a successful
// submit or for one of the semantic sentinels.
func TestHTTPMalformedBodyIsBadRequest(t *testing.T) {
	url := newServer(t)
	resp, err := http.Post(url+"/submit", "application/json", strings.NewReader("{not json"))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("malformed body status = %d, want 400", resp.StatusCode)
	}
}

// /submit rejects non-POST methods.
func TestHTTPSubmitWrongMethod(t *testing.T) {
	url := newServer(t)
	resp, err := http.Get(url + "/submit")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("GET /submit status = %d, want 405", resp.StatusCode)
	}
}

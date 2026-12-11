package contracts

import (
	"encoding/json"
	"testing"
)

// TestDigestDeterministic locks the core property every adapter relies on for
// idempotency: the same (producer, kind, payload) always hashes to the same
// digest, and the hash is stable across repeated calls.
func TestDigestDeterministic(t *testing.T) {
	env, err := NewEnvelope(NSHayagriva, Producer{Product: "hayagriva", Version: "1"},
		"DiscoveryBundle", DiscoveryBundle{BundleID: "b-1"})
	if err != nil {
		t.Fatal(err)
	}
	d1 := Digest(env)
	d2 := Digest(env)
	if d1 == "" {
		t.Fatal("digest is empty")
	}
	if d1 != d2 {
		t.Fatalf("Digest not stable: %q vs %q", d1, d2)
	}
	if len(d1) != 64 { // sha256 hex
		t.Fatalf("digest length = %d, want 64", len(d1))
	}
}

// TestDigestWhitespaceInsensitive is the invariant the file adapter depends on:
// it stores records pretty-printed (indented), so the payload bytes it reads
// back differ from the compact bytes at emit time. Digest must compact the
// payload so both yield the same digest and a re-submit is idempotent.
func TestDigestWhitespaceInsensitive(t *testing.T) {
	p := Producer{Product: "trishul", Version: "1"}
	compact := Envelope{
		Version: SchemaVersion, Namespace: NSTrishul, Producer: p, Kind: "K",
		Payload: json.RawMessage(`{"a":1,"b":[2,3]}`),
	}
	indented := compact
	indented.Payload = json.RawMessage("{\n  \"a\": 1,\n  \"b\": [\n    2,\n    3\n  ]\n}")
	if Digest(compact) != Digest(indented) {
		t.Fatalf("digest must be insensitive to payload whitespace: %q vs %q",
			Digest(compact), Digest(indented))
	}
}

// TestDigestDistinguishesInputs confirms the digest covers producer product,
// kind and payload: changing any of the three changes the digest, so distinct
// records never share a receipt.
func TestDigestDistinguishesInputs(t *testing.T) {
	base := Envelope{
		Version: SchemaVersion, Namespace: NSTrishul,
		Producer: Producer{Product: "trishul"}, Kind: "K",
		Payload: json.RawMessage(`{"x":1}`),
	}
	bd := Digest(base)

	diffProduct := base
	diffProduct.Producer = Producer{Product: "akira"}

	diffKind := base
	diffKind.Kind = "K2"

	diffPayload := base
	diffPayload.Payload = json.RawMessage(`{"x":2}`)

	for name, e := range map[string]Envelope{
		"product": diffProduct, "kind": diffKind, "payload": diffPayload,
	} {
		if Digest(e) == bd {
			t.Errorf("changing %s must change the digest", name)
		}
	}

	// Producer version is deliberately NOT part of identity: the same content
	// from the same product is the same record regardless of the build that
	// emitted it.
	sameExceptVersion := base
	sameExceptVersion.Producer = Producer{Product: "trishul", Version: "9.9.9"}
	if Digest(sameExceptVersion) != bd {
		t.Error("producer version must not affect the content digest")
	}
}

// TestDigestKeyOrderSensitive documents a known limitation: Digest does NOT
// canonicalize JSON object key order, so two semantically-equal payloads with
// keys in different order hash differently. Producers must emit stable key
// ordering for idempotency to hold. This test pins the current behavior so a
// future change to it is a deliberate, reviewed decision.
func TestDigestKeyOrderSensitive(t *testing.T) {
	a := Envelope{Producer: Producer{Product: "p"}, Kind: "K", Payload: json.RawMessage(`{"a":1,"b":2}`)}
	b := a
	b.Payload = json.RawMessage(`{"b":2,"a":1}`)
	if Digest(a) == Digest(b) {
		t.Fatal("unexpected: Digest now canonicalizes key order; update the doc comment and callers")
	}
}

// TestDigestZeroValue guards against a panic on a zero Envelope (nil payload)
// and confirms it is still deterministic.
func TestDigestZeroValue(t *testing.T) {
	var e Envelope
	d1, d2 := Digest(e), Digest(e)
	if d1 == "" || d1 != d2 {
		t.Fatalf("zero-envelope digest not stable/non-empty: %q vs %q", d1, d2)
	}
}

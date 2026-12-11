package contracts

import (
	"encoding/json"
	"testing"
)

// TestForwardCompatUnknownFieldsIgnored locks the central additive-versioning
// contract (doc.go): a same-major producer may add optional fields a consumer
// does not model, and the consumer must still decode the record, ignoring the
// unknown fields. This guards against anyone tightening Decode with
// DisallowUnknownFields, which would break forward compatibility.
func TestForwardCompatUnknownFieldsIgnored(t *testing.T) {
	// An envelope wire form carrying unknown fields at both the envelope level
	// and inside the payload, as a newer minor producer might emit.
	wire := `{
		"version": "` + SchemaVersion + `",
		"namespace": "hayagriva",
		"producer": {"product": "hayagriva", "future_producer_field": "x"},
		"kind": "DiscoveryBundle",
		"emitted_at": "2026-01-02T03:04:05Z",
		"future_envelope_field": {"nested": true},
		"payload": {
			"bundle_id": "b-1",
			"scope": ["example.test"],
			"future_bundle_field": 42
		}
	}`

	var env Envelope
	if err := json.Unmarshal([]byte(wire), &env); err != nil {
		t.Fatalf("envelope with unknown fields must still decode: %v", err)
	}
	if env.Kind != "DiscoveryBundle" || env.Producer.Product != "hayagriva" {
		t.Fatalf("known fields lost: %+v", env)
	}

	var b DiscoveryBundle
	if err := env.Decode(&b); err != nil {
		t.Fatalf("payload with unknown fields must still decode: %v", err)
	}
	if b.BundleID != "b-1" || len(b.Scope) != 1 || b.Scope[0] != "example.test" {
		t.Fatalf("known payload fields lost: %+v", b)
	}
}

// TestBackwardCompatMissingFieldsAreZero is the other half of the additive rule:
// a record missing newer optional fields decodes them to zero values rather
// than failing. A consumer-ahead envelope is still decodable.
func TestBackwardCompatMissingFieldsAreZero(t *testing.T) {
	wire := `{"version":"0.0.1","namespace":"trishul","kind":"CodeAnalysisBundle","payload":{"run_id":"r1"}}`
	var env Envelope
	if err := json.Unmarshal([]byte(wire), &env); err != nil {
		t.Fatal(err)
	}
	// Optional envelope fields absent from the wire decode to their zero values.
	if env.Receipt != nil {
		t.Errorf("absent receipt should be nil, got %+v", env.Receipt)
	}
	if len(env.EvidenceRefs) != 0 {
		t.Errorf("absent evidence_refs should be empty, got %+v", env.EvidenceRefs)
	}

	var c CodeAnalysisBundle
	if err := env.Decode(&c); err != nil {
		t.Fatal(err)
	}
	if c.RunID != "r1" || c.Incremental || c.SourceClaims != nil {
		t.Fatalf("missing optional fields should be zero values: %+v", c)
	}
}

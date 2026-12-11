package contracts

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// TestNewEnvelopeStampsFields confirms NewEnvelope stamps the current schema
// version and a UTC, present emit timestamp, and copies namespace/producer/kind
// through unchanged.
func TestNewEnvelopeStampsFields(t *testing.T) {
	before := time.Now().UTC()
	p := Producer{Product: "akira", Version: "1.2.3", InstanceID: "run-7"}
	env, err := NewEnvelope(NSAkira, p, "AssessmentSnapshot", AssessmentSnapshot{SnapshotID: "s1"})
	if err != nil {
		t.Fatal(err)
	}
	after := time.Now().UTC()

	if env.Version != SchemaVersion {
		t.Errorf("version = %q, want %q", env.Version, SchemaVersion)
	}
	if env.Namespace != NSAkira || env.Producer != p || env.Kind != "AssessmentSnapshot" {
		t.Errorf("header fields not copied through: %+v", env)
	}
	if env.EmittedAt.IsZero() {
		t.Fatal("EmittedAt must be set")
	}
	if env.EmittedAt.Location() != time.UTC {
		t.Errorf("EmittedAt must be UTC, got %v", env.EmittedAt.Location())
	}
	if env.EmittedAt.Before(before) || env.EmittedAt.After(after) {
		t.Errorf("EmittedAt %v not within [%v, %v]", env.EmittedAt, before, after)
	}
}

// TestEnvelopeTimestampRoundTrip confirms EmittedAt survives a JSON round-trip
// as a stable RFC3339 instant — IDs and timestamps are load-bearing for receipt
// dedup and audit, so they must not drift across (de)serialization.
func TestEnvelopeTimestampRoundTrip(t *testing.T) {
	env, err := NewEnvelope(NSTrishul, Producer{Product: "trishul"}, "K", map[string]int{"a": 1})
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(env)
	if err != nil {
		t.Fatal(err)
	}
	// The wire form must be RFC3339 (contains a 'T' and ends 'Z' for UTC).
	if !strings.Contains(string(b), env.EmittedAt.Format(time.RFC3339Nano)) {
		t.Errorf("emitted_at not serialized as RFC3339: %s", b)
	}

	var got Envelope
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	if !got.EmittedAt.Equal(env.EmittedAt) {
		t.Errorf("EmittedAt drifted across round-trip: %v != %v", got.EmittedAt, env.EmittedAt)
	}
}

// TestNewEnvelopeMarshalError confirms a payload that cannot be JSON-encoded is
// surfaced as an error rather than producing an envelope with a silently empty
// or corrupt payload.
func TestNewEnvelopeMarshalError(t *testing.T) {
	_, err := NewEnvelope(NSTrishul, Producer{Product: "trishul"}, "K", make(chan int))
	if err == nil {
		t.Fatal("expected an error marshaling an unencodable payload")
	}
}

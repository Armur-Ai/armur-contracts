package contracts

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestEnvelopeValidate_WellFormed(t *testing.T) {
	env, err := NewEnvelope(NSHayagriva, Producer{Product: "hayagriva"},
		"DiscoveryBundle", DiscoveryBundle{BundleID: "b-1"})
	if err != nil {
		t.Fatal(err)
	}
	if err := env.Validate(); err != nil {
		t.Fatalf("a freshly built envelope must validate: %v", err)
	}

	// With a well-formed evidence ref attached, it still validates.
	env.EvidenceRefs = []EvidenceRef{{ID: "e1", Available: true}}
	if err := env.Validate(); err != nil {
		t.Fatalf("envelope with a valid evidence ref should validate: %v", err)
	}
}

func TestEnvelopeValidate_Malformed(t *testing.T) {
	good := func() Envelope {
		e, _ := NewEnvelope(NSTrishul, Producer{Product: "trishul"}, "K", map[string]int{"a": 1})
		return e
	}

	cases := []struct {
		name   string
		mutate func(*Envelope)
		want   string // substring expected in the error
	}{
		{"empty version", func(e *Envelope) { e.Version = "" }, "version"},
		{"bad version", func(e *Envelope) { e.Version = "not-a-version" }, "version"},
		{"empty namespace", func(e *Envelope) { e.Namespace = "" }, "namespace"},
		{"empty kind", func(e *Envelope) { e.Kind = "" }, "kind"},
		{"nil payload", func(e *Envelope) { e.Payload = nil }, "payload"},
		{"empty payload", func(e *Envelope) { e.Payload = json.RawMessage("") }, "payload"},
		{"invalid json payload", func(e *Envelope) { e.Payload = json.RawMessage("{not json") }, "valid JSON"},
		{"bad evidence ref", func(e *Envelope) {
			e.EvidenceRefs = []EvidenceRef{{ID: "", Available: true}}
		}, "evidence_refs[0]"},
	}
	for _, c := range cases {
		env := good()
		c.mutate(&env)
		err := env.Validate()
		if err == nil {
			t.Errorf("%s: want error, got nil", c.name)
			continue
		}
		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error %q does not mention %q", c.name, err, c.want)
		}
	}
}

// Validate and CheckEnvelope are complementary and independent: a structurally
// valid envelope can still be schema-incompatible, and both must be run.
func TestEnvelopeValidateVsCheckEnvelope(t *testing.T) {
	env, _ := NewEnvelope(NSTrishul, Producer{Product: "trishul"}, "K", map[string]int{"a": 1})
	env.Version = "2.0.0" // well-formed, but a future major

	if err := env.Validate(); err != nil {
		t.Fatalf("structurally valid envelope should pass Validate: %v", err)
	}
	if lvl, err := CheckEnvelope(env); err == nil || lvl.OK() {
		t.Fatalf("CheckEnvelope must reject a future-major envelope: lvl=%v err=%v", lvl, err)
	}
}

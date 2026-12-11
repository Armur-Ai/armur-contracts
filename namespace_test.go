package contracts

import (
	"encoding/json"
	"testing"
)

func TestNamespaceValid(t *testing.T) {
	for _, ns := range []Namespace{
		NSPentestSwarm, NSAkira, NSHayagriva, NSEngira, NSTrishul, NSDhantra,
	} {
		if !ns.Valid() {
			t.Errorf("namespace %q should be valid", ns)
		}
	}
	for _, ns := range []Namespace{"", "unknown", "SWARM", "akira ", "seventh-product"} {
		if ns.Valid() {
			t.Errorf("namespace %q should be invalid", ns)
		}
	}
}

// Namespace.Valid is opt-in: Envelope.Validate must still accept a well-formed
// envelope whose namespace is not (yet) a known product, so introducing a new
// product namespace stays an additive change.
func TestEnvelopeValidateDoesNotRequireKnownNamespace(t *testing.T) {
	env := Envelope{
		Version:   SchemaVersion,
		Namespace: "seventh-product", // not in the known set
		Kind:      "SomeKind",
		Payload:   json.RawMessage(`{}`),
	}
	if env.Namespace.Valid() {
		t.Fatal("precondition: namespace should be unknown")
	}
	if err := env.Validate(); err != nil {
		t.Errorf("Validate must not reject an unknown-but-non-empty namespace: %v", err)
	}
}

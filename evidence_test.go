package contracts

import "testing"

func TestEvidenceRefValidate(t *testing.T) {
	cases := []struct {
		name string
		ref  EvidenceRef
		ok   bool
	}{
		{"available", EvidenceRef{ID: "e1", Available: true}, true},
		{"available with digest", EvidenceRef{ID: "e1", Digest: "sha256:...", Available: true}, true},
		{"unavailable missing", EvidenceRef{ID: "e2", Available: false, UnavailableReason: EvidenceMissing}, true},
		{"unavailable expired", EvidenceRef{ID: "e2", Available: false, UnavailableReason: EvidenceExpired}, true},
		{"unavailable redacted", EvidenceRef{ID: "e2", Available: false, UnavailableReason: EvidenceRedacted}, true},

		{"empty id", EvidenceRef{Available: true}, false},
		{"available but has reason", EvidenceRef{ID: "e3", Available: true, UnavailableReason: EvidenceMissing}, false},
		{"unavailable no reason", EvidenceRef{ID: "e4", Available: false}, false},
		{"unavailable bad reason", EvidenceRef{ID: "e5", Available: false, UnavailableReason: "gone"}, false},
	}
	for _, c := range cases {
		err := c.ref.Validate()
		if c.ok && err != nil {
			t.Errorf("%s: want valid, got error %v", c.name, err)
		}
		if !c.ok && err == nil {
			t.Errorf("%s: want error, got nil", c.name)
		}
	}
}

// The zero-value EvidenceRef (empty id, Available:false, no reason) must be
// rejected — it is the exact "silently empty" shape the type doc forbids.
func TestEvidenceRefZeroValueInvalid(t *testing.T) {
	var r EvidenceRef
	if err := r.Validate(); err == nil {
		t.Error("zero-value EvidenceRef must be invalid")
	}
}

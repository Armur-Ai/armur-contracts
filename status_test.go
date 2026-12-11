package contracts

import "testing"

func TestClaimStatusValid(t *testing.T) {
	valid := []ClaimStatus{
		StatusDeclared, StatusAdjudicatedSource, StatusRuntimeConfirmed,
		StatusRefuted, StatusUnknown,
	}
	for _, s := range valid {
		if !s.Valid() {
			t.Errorf("ClaimStatus %q should be valid", s)
		}
	}
	invalid := []ClaimStatus{"", "vulnerable", "fixed", "true", "Declared", "DECLARED"}
	for _, s := range invalid {
		if s.Valid() {
			t.Errorf("ClaimStatus %q should be invalid", s)
		}
	}
}

func TestTrustStatusValid(t *testing.T) {
	valid := []TrustStatus{
		TrustObserved, TrustAttested, TrustAsserted, TrustInferred, TrustUnknown,
	}
	for _, s := range valid {
		if !s.Valid() {
			t.Errorf("TrustStatus %q should be valid", s)
		}
	}
	invalid := []TrustStatus{"", "trusted", "verified", "Observed", "yes"}
	for _, s := range invalid {
		if s.Valid() {
			t.Errorf("TrustStatus %q should be invalid", s)
		}
	}
}

// The zero value of both enums must be rejected so a producer cannot emit an
// under-specified claim/observation that silently decodes to an empty status.
func TestStatusZeroValueInvalid(t *testing.T) {
	var cs ClaimStatus
	var ts TrustStatus
	if cs.Valid() {
		t.Error("zero ClaimStatus must be invalid")
	}
	if ts.Valid() {
		t.Error("zero TrustStatus must be invalid")
	}
}

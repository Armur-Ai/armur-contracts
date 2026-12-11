package contracts

import (
	"fmt"
	"testing"
)

func TestVersionString(t *testing.T) {
	cases := map[string]Version{
		"1.2.3": {1, 2, 3},
		"0.0.0": {0, 0, 0},
		"2.0.0": {2, 0, 0},
	}
	for want, v := range cases {
		if got := v.String(); got != want {
			t.Errorf("Version%+v.String() = %q, want %q", v, got, want)
		}
	}
	// A two-part version parses with Patch defaulting to 0 and renders in full.
	v, err := ParseVersion("3.4")
	if err != nil {
		t.Fatal(err)
	}
	if v.String() != "3.4.0" {
		t.Errorf("two-part version rendered as %q, want 3.4.0", v.String())
	}
}

func TestCompatLevelString(t *testing.T) {
	cases := map[CompatLevel]string{
		CompatExact:         "exact",
		CompatConsumerAhead: "consumer-ahead",
		CompatProducerAhead: "producer-ahead",
		CompatIncompatible:  "incompatible",
		CompatLevel(99):     "unknown", // the default branch
	}
	for lvl, want := range cases {
		if got := lvl.String(); got != want {
			t.Errorf("CompatLevel(%d).String() = %q, want %q", lvl, got, want)
		}
	}
}

func TestCompatLevelOK(t *testing.T) {
	for _, lvl := range []CompatLevel{CompatExact, CompatConsumerAhead, CompatProducerAhead} {
		if !lvl.OK() {
			t.Errorf("%v should be OK()", lvl)
		}
	}
	if CompatIncompatible.OK() {
		t.Error("incompatible must not be OK()")
	}
}

// CheckSchema must accept a two-part producer version (no patch) and compare it
// on major.minor exactly as a three-part version. Derived from SchemaVersion so
// it stays correct across future version bumps.
func TestCheckSchemaTwoPartProducer(t *testing.T) {
	cv, err := ParseVersion(SchemaVersion)
	if err != nil {
		t.Fatal(err)
	}
	twoPart := fmt.Sprintf("%d.%d", cv.Major, cv.Minor)
	lvl, err := CheckSchema(twoPart)
	if err != nil || lvl != CompatExact {
		t.Fatalf("CheckSchema(%q) = %v, %v; want exact, nil", twoPart, lvl, err)
	}
}

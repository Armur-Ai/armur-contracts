package contracts

import (
	"errors"
	"fmt"
	"testing"
)

// The transport contract exists to keep failure modes distinguishable (see
// transport.go). Guard that every sentinel has a non-empty message and that no
// two sentinels share a string — an accidental collision would let errors.Is
// conflate two failure modes a receiver must not conflate.
func TestTransportErrorsDistinct(t *testing.T) {
	sentinels := []TransportError{
		ErrAbsentPeer, ErrPartialResult, ErrStaleBaseline,
		ErrFailedOperation, ErrUnsupportedKind,
	}
	seen := map[string]bool{}
	for _, e := range sentinels {
		msg := e.Error()
		if msg == "" {
			t.Errorf("sentinel %v has an empty message", e)
		}
		if seen[msg] {
			t.Errorf("duplicate sentinel message %q", msg)
		}
		seen[msg] = true
	}
}

// errors.Is must match a directly-returned sentinel and, equally, must NOT match
// a different one — so a caller can branch on the exact failure mode.
func TestTransportErrorsIs(t *testing.T) {
	if !errors.Is(ErrAbsentPeer, ErrAbsentPeer) {
		t.Error("ErrAbsentPeer must match itself")
	}
	if errors.Is(ErrAbsentPeer, ErrFailedOperation) {
		t.Error("distinct sentinels must not match")
	}
	// Wrapped with %w, it is still discoverable by errors.Is.
	wrapped := fmt.Errorf("fetch failed: %w", ErrAbsentPeer)
	if !errors.Is(wrapped, ErrAbsentPeer) {
		t.Error("a wrapped sentinel must still be matched by errors.Is")
	}
}

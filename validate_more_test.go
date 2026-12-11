package contracts

import (
	"reflect"
	"testing"
)

// TestValidateSnapshot_EmptyIDs covers the ProblemEmptyID path for both a node
// and an edge with no id — a previously untested branch.
func TestValidateSnapshot_EmptyIDs(t *testing.T) {
	s := AssessmentSnapshot{
		Nodes: []GraphNode{{ID: "a"}, {ID: ""}},
		Edges: []GraphEdge{{ID: "", From: "a", To: "a"}},
	}
	var emptyID int
	for _, p := range ValidateSnapshot(s) {
		if p.Kind == ProblemEmptyID {
			emptyID++
		}
	}
	if emptyID < 2 {
		t.Fatalf("expected empty_id problems for the blank node and edge, got %d", emptyID)
	}
	if s.Validate() == nil {
		t.Error("Validate() must fail when ids are empty")
	}
}

// TestValidateSnapshot_ExploitabilityBounds pins the inclusive [0,1] boundary:
// exactly 0 and exactly 1 are valid; anything just outside is flagged.
func TestValidateSnapshot_ExploitabilityBounds(t *testing.T) {
	mk := func(x float64) AssessmentSnapshot {
		return AssessmentSnapshot{
			Nodes: []GraphNode{{ID: "a"}, {ID: "b"}},
			Edges: []GraphEdge{{ID: "e", From: "a", To: "b", Exploitability: x}},
		}
	}
	hasBad := func(s AssessmentSnapshot) bool {
		for _, p := range ValidateSnapshot(s) {
			if p.Kind == ProblemBadExploitability {
				return true
			}
		}
		return false
	}
	for _, ok := range []float64{0, 0.0001, 0.5, 1} {
		if hasBad(mk(ok)) {
			t.Errorf("exploitability %v should be in range", ok)
		}
	}
	for _, bad := range []float64{-0.0001, -1, 1.0001, 2} {
		if !hasBad(mk(bad)) {
			t.Errorf("exploitability %v should be flagged", bad)
		}
	}
}

// TestValidateSnapshot_EmptyEndpoints covers edges whose From/To are empty
// strings (distinct from pointing at a non-existent node): both must be flagged
// as dangling.
func TestValidateSnapshot_EmptyEndpoints(t *testing.T) {
	s := AssessmentSnapshot{
		Nodes: []GraphNode{{ID: "a"}},
		Edges: []GraphEdge{{ID: "e", From: "", To: ""}},
	}
	var dangling int
	for _, p := range ValidateSnapshot(s) {
		if p.Kind == ProblemDanglingEdge && p.Ref == "e" {
			dangling++
		}
	}
	if dangling != 2 {
		t.Fatalf("empty From and To should each be flagged, got %d dangling_edge problems", dangling)
	}
}

// TestValidateDiscoveryBundle_ValuelessWithoutRef covers a component that has
// neither a value nor a ref: the problem must be located by its index since
// there is no ref to name it.
func TestValidateDiscoveryBundle_ValuelessWithoutRef(t *testing.T) {
	b := DiscoveryBundle{Components: []ComponentObservation{{Kind: "host", Value: ""}}}
	problems := ValidateDiscoveryBundle(b)
	found := false
	for _, p := range problems {
		if p.Kind == ProblemEmptyValue && p.Ref == "components[0]" {
			found = true
		}
	}
	if !found {
		t.Fatalf("valueless ref-less component should be flagged by index, got %v", problems)
	}
}

// TestValidateDeterministicOrder guards the "deterministic ordering in
// serialized output" rule: the validators iterate record slices in order and
// use maps only for membership, so the problem list — and the summary error —
// must be identical across repeated runs.
func TestValidateDeterministicOrder(t *testing.T) {
	s := AssessmentSnapshot{
		Nodes: []GraphNode{{ID: "a"}, {ID: "a"}, {ID: ""}}, // dup + empty
		Edges: []GraphEdge{
			{ID: "e1", From: "a", To: "ghost"},                // dangling target
			{ID: "e1", From: "a", To: "a", Exploitability: 9}, // dup id + bad weight
		},
		Paths: []AttackPath{{Objective: "", Steps: []PathStep{{EdgeID: "nope"}}}},
	}
	first := ValidateSnapshot(s)
	if len(first) == 0 {
		t.Fatal("expected problems")
	}
	for i := 0; i < 20; i++ {
		if got := ValidateSnapshot(s); !reflect.DeepEqual(got, first) {
			t.Fatalf("problem ordering is not deterministic:\n first: %v\n got:   %v", first, got)
		}
	}
	// The one-call error form must likewise be stable.
	e1, e2 := s.Validate().Error(), s.Validate().Error()
	if e1 != e2 {
		t.Fatalf("error summary not deterministic:\n %q\n %q", e1, e2)
	}
}

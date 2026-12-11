package contracts

import (
	"encoding/json"
	"fmt"
	"time"
)

// Namespace scopes identifiers and records to an owning product so that IDs
// from different producers never collide.
type Namespace string

const (
	NSPentestSwarm Namespace = "swarm"
	NSAkira        Namespace = "akira"
	NSHayagriva    Namespace = "hayagriva"
	NSEngira       Namespace = "engira"
	NSTrishul      Namespace = "trishul"
	NSDhantra      Namespace = "dhantra"
)

// Valid reports whether n is one of the six known product namespaces.
//
// This is an opt-in strictness check for a consumer that wants to reject records
// from an unrecognized producer; Envelope.Validate deliberately does NOT call it
// and only requires a non-empty namespace, so that adding a seventh product
// later stays an additive, non-breaking change for existing consumers.
func (n Namespace) Valid() bool {
	switch n {
	case NSPentestSwarm, NSAkira, NSHayagriva, NSEngira, NSTrishul, NSDhantra:
		return true
	default:
		return false
	}
}

// Producer identifies who emitted a record (for attribution and provenance).
type Producer struct {
	Product    string `json:"product"`               // e.g. "trishul"
	Version    string `json:"version"`               // producer build/version
	InstanceID string `json:"instance_id,omitempty"` // opaque run/instance id
}

// Receipt is the durable outbox/inbox acknowledgement for an exchanged record.
// Delivery is at-least-once; receivers deduplicate on (JobRef, Digest).
type Receipt struct {
	JobRef   JobRef    `json:"job_ref"`
	IssuedAt time.Time `json:"issued_at"`
	Digest   string    `json:"digest"` // content digest of the delivered bytes
}

// JobRef is an opaque, purpose-limited reference to a unit of work or an
// exchanged record. It is NOT a filesystem path — a receiver cannot use it to
// read arbitrary sender/host paths.
type JobRef string

// EvidenceRef points at an evidence blob by id + digest. Blobs may be missing,
// expired or redacted; such a ref stays explicitly unavailable rather than
// silently empty.
type EvidenceRef struct {
	ID                string `json:"id"`
	MediaType         string `json:"media_type,omitempty"`
	Digest            string `json:"digest,omitempty"`
	Available         bool   `json:"available"`
	UnavailableReason string `json:"unavailable_reason,omitempty"` // missing|expired|redacted
}

// The defined reasons an evidence blob is unavailable. Using these constants
// avoids free-text typos that would defeat consumer-side handling.
const (
	EvidenceMissing  = "missing"  // the blob was never captured or has been deleted
	EvidenceExpired  = "expired"  // the blob existed but its retention window lapsed
	EvidenceRedacted = "redacted" // the blob was withheld on purpose (e.g. secrets)
)

// Validate enforces the "explicitly unavailable rather than silently empty"
// invariant (see the type doc): a ref must carry an id, an unavailable ref must
// give one of the defined reasons, and an available ref must not carry an
// unavailable reason. It returns nil when the ref is well-formed.
func (r EvidenceRef) Validate() error {
	if r.ID == "" {
		return fmt.Errorf("contracts: evidence ref has an empty id")
	}
	switch {
	case r.Available && r.UnavailableReason != "":
		return fmt.Errorf("contracts: evidence ref %q is available but carries unavailable_reason %q", r.ID, r.UnavailableReason)
	case !r.Available:
		switch r.UnavailableReason {
		case EvidenceMissing, EvidenceExpired, EvidenceRedacted:
		case "":
			return fmt.Errorf("contracts: evidence ref %q is unavailable but gives no reason", r.ID)
		default:
			return fmt.Errorf("contracts: evidence ref %q has unknown unavailable_reason %q (want missing|expired|redacted)", r.ID, r.UnavailableReason)
		}
	}
	return nil
}

// SourceRevisionRef is the immutable identity of a scanned/analyzed source
// revision. A branch or tag is a locator, not identity — identity is the commit
// id plus the tree/content digest.
type SourceRevisionRef struct {
	RepoIdentity        string   `json:"repo_identity"`    // stable repo id
	Origin              string   `json:"origin,omitempty"` // sanitized; never credential-bearing
	CommitID            string   `json:"commit_id"`
	Subdir              string   `json:"subdir,omitempty"`      // workspace/subdirectory
	TreeDigest          string   `json:"tree_digest,omitempty"` // content digest
	Dirty               bool     `json:"dirty"`                 // dirty-worktree
	DiffDigest          string   `json:"diff_digest,omitempty"` // captured diff digest when dirty
	SubmoduleProvenance []string `json:"submodule_provenance,omitempty"`
}

// TrustStatus describes how strongly a claim/binding is substantiated.
type TrustStatus string

const (
	TrustObserved TrustStatus = "observed"
	TrustAttested TrustStatus = "attested"
	TrustAsserted TrustStatus = "asserted"
	TrustInferred TrustStatus = "inferred"
	TrustUnknown  TrustStatus = "unknown"
)

// Valid reports whether t is one of the defined trust tiers. The empty string
// is NOT valid: a record must state its trust level explicitly rather than
// leave it to a zero-value default, so a consumer can reject an under-specified
// producer at the boundary.
func (t TrustStatus) Valid() bool {
	switch t {
	case TrustObserved, TrustAttested, TrustAsserted, TrustInferred, TrustUnknown:
		return true
	default:
		return false
	}
}

// ClaimStatus keeps the three evidence tiers distinguishable. Nothing is ever a
// bare "vulnerable=true": a tool result is Declared, an adjudicated source
// weakness is AdjudicatedSource, and only a runtime demonstration is
// RuntimeConfirmed.
type ClaimStatus string

const (
	StatusDeclared          ClaimStatus = "declared"           // native tool result, unadjudicated
	StatusAdjudicatedSource ClaimStatus = "adjudicated_source" // source weakness supported by a validator
	StatusRuntimeConfirmed  ClaimStatus = "runtime_confirmed"  // demonstrated against a running target
	StatusRefuted           ClaimStatus = "refuted"
	StatusUnknown           ClaimStatus = "unknown"
)

// Valid reports whether c is one of the defined evidence tiers. The empty
// string is NOT valid: although several records document "defaults to
// declared", that intent must be made explicit by setting StatusDeclared — a
// bare zero value is an under-specified claim, not a declared one, and keeping
// it invalid stops the three tiers (declared / adjudicated_source /
// runtime_confirmed) from collapsing into an ambiguous default.
func (c ClaimStatus) Valid() bool {
	switch c {
	case StatusDeclared, StatusAdjudicatedSource, StatusRuntimeConfirmed, StatusRefuted, StatusUnknown:
		return true
	default:
		return false
	}
}

// Envelope is the versioned wrapper every exchanged record travels in. The
// payload is an opaque JSON document whose shape is given by Kind.
type Envelope struct {
	Version      string          `json:"version"` // == SchemaVersion at emit time
	Namespace    Namespace       `json:"namespace"`
	Producer     Producer        `json:"producer"`
	Kind         string          `json:"kind"` // e.g. "DiscoveryBundle", "CodeAnalysisBundle"
	EmittedAt    time.Time       `json:"emitted_at"`
	EvidenceRefs []EvidenceRef   `json:"evidence_refs,omitempty"`
	Receipt      *Receipt        `json:"receipt,omitempty"`
	Payload      json.RawMessage `json:"payload"`
}

// NewEnvelope wraps a payload record of the given kind. The payload is
// JSON-encoded; callers typically pass one of the record types in this package.
func NewEnvelope(ns Namespace, p Producer, kind string, payload any) (Envelope, error) {
	b, err := json.Marshal(payload)
	if err != nil {
		return Envelope{}, err
	}
	return Envelope{
		Version:   SchemaVersion,
		Namespace: ns,
		Producer:  p,
		Kind:      kind,
		EmittedAt: time.Now().UTC(),
		Payload:   json.RawMessage(b),
	}, nil
}

// Decode unmarshals the envelope payload into dst.
func (e Envelope) Decode(dst any) error { return json.Unmarshal(e.Payload, dst) }

// Validate checks that an envelope is structurally well-formed before its
// payload is trusted. It is the complement of CheckEnvelope, which only judges
// schema-version compatibility: a consumer typically runs Validate first (is
// this a well-formed envelope at all?) and CheckEnvelope next (can I decode
// this schema major?).
//
// It requires a parseable version, a namespace, a kind, and a payload that is
// syntactically valid JSON, and it validates every attached EvidenceRef. The
// payload's *shape* is not inspected here — that is Kind-specific and belongs to
// the decoded record's own Validate (e.g. DiscoveryBundle.Validate). The checks
// run in a fixed order so the returned error is deterministic.
func (e Envelope) Validate() error {
	if _, err := ParseVersion(e.Version); err != nil {
		return fmt.Errorf("contracts: envelope version: %w", err)
	}
	if e.Namespace == "" {
		return fmt.Errorf("contracts: envelope has an empty namespace")
	}
	if e.Kind == "" {
		return fmt.Errorf("contracts: envelope has an empty kind")
	}
	if len(e.Payload) == 0 {
		return fmt.Errorf("contracts: envelope has an empty payload")
	}
	if !json.Valid(e.Payload) {
		return fmt.Errorf("contracts: envelope payload is not valid JSON")
	}
	for i, ref := range e.EvidenceRefs {
		if err := ref.Validate(); err != nil {
			return fmt.Errorf("contracts: envelope evidence_refs[%d]: %w", i, err)
		}
	}
	return nil
}

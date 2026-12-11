package contracts

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
)

// Digest is the canonical content digest of an exchanged record: a stable hash
// over (producer.product, kind, payload). Adapters use it for idempotency — the
// same bytes always produce the same digest and therefore the same receipt — so
// all transports agree on record identity. The producer build version is
// deliberately excluded: the same content from the same product is the same
// record regardless of the build that emitted it.
//
// The payload is compacted before hashing, so insignificant whitespace (e.g. a
// pretty-printed record read back from the file adapter) does not change the
// digest. It is NOT otherwise canonicalized: JSON object key order is
// significant, so a producer must emit stable key ordering for two semantically
// equal payloads to share a digest.
func Digest(env Envelope) string {
	h := sha256.New()
	h.Write([]byte(env.Producer.Product))
	h.Write([]byte{0})
	h.Write([]byte(env.Kind))
	h.Write([]byte{0})
	b, _ := json.Marshal(env.Payload)
	h.Write(b)
	return hex.EncodeToString(h.Sum(nil))
}

package vault_test

import (
	"testing"

	evault "go.rtnl.ai/endeavor/pkg/vault"
)

// TestULIDIdentifier_BytesFromID_IDFromBytes_roundtrip ensures raw 16-byte ULID octets
// round-trip through BytesFromID and IDFromBytes without corruption.
func TestULIDIdentifier_BytesFromID_IDFromBytes_roundtrip(t *testing.T) {
	// Setup: canonical ULID string (26 Crockford-encoded chars).
	const canonical = "01ARZ3NDEKTSV4RRFFQ69G5FAV"
	id := evault.ULIDIdentifier{}

	// Exercise: string → raw octets.
	raw, err := id.BytesFromID(canonical)
	if err != nil {
		t.Fatalf("BytesFromID: %v", err)
	}
	if len(raw) != 16 {
		t.Fatalf("want 16 raw bytes, got %d", len(raw))
	}

	// Exercise / expect: raw octets → same canonical string.
	got, err := id.IDFromBytes(raw)
	if err != nil {
		t.Fatalf("IDFromBytes: %v", err)
	}
	if got != canonical {
		t.Fatalf("roundtrip: got %q want %q", got, canonical)
	}
}

// TestULIDIdentifier_IDFromBytes_wrongLength ensures IDFromBytes rejects non-16-byte inputs.
func TestULIDIdentifier_IDFromBytes_wrongLength(t *testing.T) {
	id := evault.ULIDIdentifier{}

	// Exercise: too short.
	if _, err := id.IDFromBytes([]byte{1, 2, 3}); err == nil {
		t.Fatal("expected error for wrong byte length")
	}
}

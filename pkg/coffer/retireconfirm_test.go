package coffer

import (
	"bytes"
	"database/sql"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config"
	models "go.rtnl.ai/endeavor/pkg/store/models/v1"
)

// TestConfirmRetireKey covers the hex-match contract end-to-end: a
// matching paste accepts, an empty line cancels, anything else fails
// with [ErrRetireConfirmMismatch]. The output table is also asserted to
// flag the active row and the retire target so the operator can sanity
// check what they're about to retire.
func TestConfirmRetireKey(t *testing.T) {
	const (
		hex1     = "00112233445566778899aabbccddeeff00112233445566778899aabbccddeeff"
		hex2     = "fedcba9876543210fedcba9876543210fedcba9876543210fedcba9876543210"
		hexWrong = "deadbeefdeadbeefdeadbeefdeadbeefdeadbeefdeadbeefdeadbeefdeadbeef"
	)
	cfg := config.CofferConfig{Keys: map[int]config.CofferPassword{
		1: config.CofferPassword(hex1),
		2: config.CofferPassword(hex2),
	}}

	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	keys := []*models.CofferKey{
		{Generation: 1, Locker: "v1", KeyID: []byte{0xAA}, Created: now},
		{Generation: 2, Locker: "v1", KeyID: []byte{0xBB}, Created: now},
		{Generation: 0, Locker: "v1", KeyID: []byte{0xCC}, Created: now,
			Retired: sql.NullTime{Valid: true, Time: now}},
	}
	activeKID := []byte{0xBB}

	t.Run("match", func(t *testing.T) {
		var out bytes.Buffer
		err := confirmRetireKey(&out, strings.NewReader(hex1+"\n"), keys, cfg, activeKID, 1)
		require.NoError(t, err)
		require.Contains(t, out.String(), "active")
		require.Contains(t, out.String(), "retire target")
	})

	t.Run("hex with trailing CRLF still matches", func(t *testing.T) {
		var out bytes.Buffer
		err := confirmRetireKey(&out, strings.NewReader(hex1+"\r\n"), keys, cfg, activeKID, 1)
		require.NoError(t, err)
	})

	t.Run("mismatch", func(t *testing.T) {
		var out bytes.Buffer
		err := confirmRetireKey(&out, strings.NewReader(hexWrong+"\n"), keys, cfg, activeKID, 1)
		require.ErrorIs(t, err, ErrRetireConfirmMismatch)
	})

	t.Run("empty line aborts", func(t *testing.T) {
		var out bytes.Buffer
		err := confirmRetireKey(&out, strings.NewReader("\n"), keys, cfg, activeKID, 1)
		require.ErrorIs(t, err, ErrRetireConfirmCanceled)
	})

	t.Run("EOF without input aborts", func(t *testing.T) {
		var out bytes.Buffer
		err := confirmRetireKey(&out, strings.NewReader(""), keys, cfg, activeKID, 1)
		require.ErrorIs(t, err, ErrRetireConfirmCanceled)
	})

	t.Run("retired rows are not listed", func(t *testing.T) {
		var out bytes.Buffer
		_ = confirmRetireKey(&out, strings.NewReader(hex1+"\n"), keys, cfg, activeKID, 1)
		// The retired row uses generation 0 above; it must not appear.
		// Other rows print at column starts via tabwriter, so search the
		// raw output for a leading "0\t"-style cell.
		require.NotContains(t, out.String(), "cc  ")
		require.NotContains(t, out.String(), "retired")
	})

	t.Run("missing generation in cfg", func(t *testing.T) {
		var out bytes.Buffer
		err := confirmRetireKey(&out, strings.NewReader(hex1+"\n"), keys, cfg, activeKID, 99)
		require.ErrorIs(t, err, ErrRetireLockerMissing)
	})
}

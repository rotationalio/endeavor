package coffer

// Operator confirmation flow for [RunOperatorRetireKey]: prints the live
// coffer key set, then verifies the operator can retype the hex password
// configured for the retiring generation before any database writes.

import (
	"bufio"
	"bytes"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
	"time"

	"go.rtnl.ai/endeavor/pkg/config"
	models "go.rtnl.ai/endeavor/pkg/store/models/v1"
)

// confirmRetireKey prints every non-retired coffer key in keys to out
// (with the row matching activeKID flagged "active" and the row matching
// gen flagged " (retire target)"), then reads a single line from in and
// constant-time compares it to cfg.Keys[gen] in its hex form. Empty input
// aborts with [ErrRetireConfirmCanceled]; a non-matching value returns
// [ErrRetireConfirmMismatch]; a missing cfg entry returns
// [ErrRetireLockerMissing] without prompting.
func confirmRetireKey(out io.Writer, in io.Reader, keys []*models.CofferKey, cfg config.CofferConfig, activeKID []byte, gen int) error {
	// Fetch the password for the specified generation from the config.
	pw, ok := cfg.Keys[gen]
	if !ok {
		return fmt.Errorf("%w (generation %d)", ErrRetireLockerMissing, gen)
	}

	// Print the list of live coffer keys, showing GEN, LOCKER, KEY ID, STATUS, and CREATED columns.
	fmt.Fprintln(out, "\nLive coffer key generations (config validated against coffer_keys):")
	tw := tabwriter.NewWriter(out, 1, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "GEN\tLOCKER\tKEY ID\tSTATUS\tCREATED")
	for _, k := range keys {
		// Skip nil keys or keys that have already been retired.
		if k == nil || k.Retired.Valid {
			continue
		}

		// Display status: "active" for the current active key, "live" otherwise.
		status := "live"
		if bytes.Equal(k.KeyID, activeKID) {
			status = "active"
		}

		// Annotate the retire target for the matching generation.
		if k.Generation == gen {
			status += " (retire target)"
		}

		// Print the key info in tabular format.
		fmt.Fprintf(tw, "%d\t%s\t%s\t%s\t%s\n",
			k.Generation, k.Locker, hex.EncodeToString(k.KeyID), status,
			k.Created.UTC().Format(time.RFC3339))
	}
	tw.Flush()

	// Prompt the operator to type the password for confirmation.
	fmt.Fprintf(out, "\nEnter the hex password for generation %d to confirm retirement (blank to abort):\n> ", gen)
	line, err := bufio.NewReader(in).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	typed := strings.TrimRight(line, "\r\n")
	if typed == "" {
		return ErrRetireConfirmCanceled
	}

	// Compare the provided password against the configured one.
	if subtle.ConstantTimeCompare([]byte(typed), []byte(string(pw))) != 1 {
		return fmt.Errorf("%w (generation %d)", ErrRetireConfirmMismatch, gen)
	}
	return nil
}

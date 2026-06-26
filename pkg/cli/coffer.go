package cli

// Operator CLI entrypoints for coffer key generation and retirement.

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"crypto/subtle"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"go.rtnl.ai/endeavor/pkg/coffer"
	store "go.rtnl.ai/endeavor/pkg/storev2"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/x/purser"
)

// The number of hex characters to confirm when retiring a key.
const confirmKeyIDChars = 5

//=============================================================================
// Generate
//=============================================================================

// CofferGenerateOptions carries the coffer generate flags.
type CofferGenerateOptions struct {
	Output    string
	Edition   string
	Register  bool
	DSN       string
	Namespace string
	PrintEnv  bool
	Stdout    io.Writer
	Stderr    io.Writer
}

// RunCofferGenerate runs the coffer generate command.
func RunCofferGenerate(ctx context.Context, opts CofferGenerateOptions) error {
	// Set up stderr for logging informational/debug messages.
	stderr := opts.Stderr
	if stderr == nil {
		stderr = os.Stderr
	}

	// Set up stdout for printing the PEM for ENDEAVOR_COFFER_KEYS if requested.
	stdout := opts.Stdout
	if stdout == nil {
		stdout = os.Stdout
	}

	// Ensure an output file path is provided.
	if opts.Output == "" {
		return fmt.Errorf("coffer generate: --output is required")
	}

	// Determine the edition of the key to generate (default to v1).
	edition := opts.Edition
	if edition == "" {
		edition = purser.EditionV1
	}

	// Generate a new X25519 private key.
	priv, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return err
	}

	// Marshal the private key to PKCS#8 DER format.
	der, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		return err
	}
	defer zero(der) // Ensure the DER bytes are wiped after use.

	// Encode the PKCS#8 private key into PEM format.
	pemBytes := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})
	defer zero(pemBytes) // Ensure the PEM bytes are wiped after use.

	// Write the new key to the specified output file, permissions 0600.
	if err = os.WriteFile(opts.Output, pemBytes, 0o600); err != nil {
		return err
	}

	// Construct the purser key spec from the PKCS#8 DER and edition.
	spec, err := purser.NewPKCS8(der, edition)
	if err != nil {
		return err
	}

	// Build the Locker abstraction from the key spec.
	lck, err := spec.Locker()
	if err != nil {
		return err
	}

	// Print info to stderr: key_id, edition, namespace, and output path.
	_, _ = fmt.Fprintf(stderr, "key_id=%x edition=%s namespace=%q output=%s\n",
		lck.KeyID(), lck.Edition(), opts.Namespace, opts.Output)

	// If requested, print base64 PKCS#8 DER on stdout for ENDEAVOR_COFFER_KEYS.
	if opts.PrintEnv {
		_, _ = fmt.Fprintln(stdout, base64.StdEncoding.EncodeToString(der))
	}

	// If --register wasn't requested, exit now (file was written above).
	if !opts.Register {
		return nil
	}

	// --register requires a DSN/database URL.
	if opts.DSN == "" {
		return fmt.Errorf("coffer generate: --register requires --dsn or ENDEAVOR_DATABASE_URL")
	}

	// Open the store/DB using the provided DSN.
	st, err := store.Open(opts.DSN)
	if err != nil {
		return err
	}
	defer st.Close()

	// Validate: should not overwrite a live key for the namespace.
	if err = rejectLiveNamespace(ctx, st, opts.Namespace); err != nil {
		return err
	}

	// Build a coffer key row and insert it.
	row, err := coffer.NewCofferKeyRow(opts.Namespace, lck)
	if err != nil {
		return err
	}
	return st.CreateCofferKey(ctx, row)
}

//=============================================================================
// Retire
//=============================================================================

// CofferRetireOptions carries the coffer retire flags.
type CofferRetireOptions struct {
	OldPath  string
	NewPath  string
	DSN      string
	NoDryRun bool
	Stdout   io.Writer
	Stderr   io.Writer
	In       io.Reader
}

// RunCofferRetire runs the coffer retire command.
func RunCofferRetire(ctx context.Context, opts CofferRetireOptions) error {
	// Set stderr for informational output, falling back to os.Stderr if not provided.
	stderr := opts.Stderr
	if stderr == nil {
		stderr = os.Stderr
	}

	// Set input reader, defaulting to os.Stdin if not provided.
	in := opts.In
	if in == nil {
		in = os.Stdin
	}

	// Ensure both old and new PEM file paths are provided.
	if opts.OldPath == "" || opts.NewPath == "" {
		return fmt.Errorf("coffer retire: --old and --new are required")
	}

	// Ensure a DSN (database URL) is provided.
	if opts.DSN == "" {
		return fmt.Errorf("coffer retire: --dsn or ENDEAVOR_DATABASE_URL is required")
	}

	// Load the old and new private keys from PEM files.
	old, err := lockerFromPEMFile(opts.OldPath)
	if err != nil {
		return fmt.Errorf("coffer retire: old key file: %w", err)
	}
	next, err := lockerFromPEMFile(opts.NewPath)
	if err != nil {
		return fmt.Errorf("coffer retire: new key file: %w", err)
	}

	// Open the database/store with the DSN.
	st, err := store.Open(opts.DSN)
	if err != nil {
		return err
	}
	defer st.Close()

	// Print all live keys in the database for operator inspection.
	if err = printLiveKeys(ctx, st, stderr); err != nil {
		return err
	}

	// Prompt the operator to enter confirmation for key retirement.
	_, _ = fmt.Fprintf(stderr, "Enter the first or last %d hex characters of the retiring key ID: ", confirmKeyIDChars)
	var typed string
	if _, err = fmt.Fscanln(in, &typed); err != nil {
		return coffer.ErrRetireConfirmCanceled
	}
	typed = strings.TrimSpace(strings.ToLower(typed))

	// Perform constant-time confirmation against key ID prefix/suffix.
	if err = confirmRetireKeyID(old.KeyID(), typed); err != nil {
		return err
	}

	// Run the retirement process (dry run unless --no-dry-run is set).
	dryRun := !opts.NoDryRun
	report, err := coffer.Retire(ctx, st, old, next, dryRun)
	if err != nil {
		return err
	}

	// Report the results of the retirement attempt.
	_, _ = fmt.Fprintf(stderr, "dry_run=%v namespace=%q candidates=%d resealed=%d retired=%v elapsed=%s\n",
		report.DryRun, report.Namespace, report.Candidates, report.Resealed, report.Retired, report.Elapsed)
	return nil
}

// rejectLiveNamespace returns [ErrNamespaceHasLiveKey] when ns already has a live row.
func rejectLiveNamespace(ctx context.Context, st coffer.CofferStore, ns string) error {
	rows, err := st.ListCofferKeys(ctx, nil)
	if err != nil {
		return err
	}
	if row, ok := liveCofferKeysByNamespace(rows)[ns]; ok {
		return fmt.Errorf("%w: namespace %q (key_id=%x)", coffer.ErrNamespaceHasLiveKey, ns, row.KeyID)
	}
	return nil
}

// printLiveKeys writes active, non-retired coffer_keys rows to stderr.
func printLiveKeys(ctx context.Context, st coffer.CofferStore, w io.Writer) error {
	rows, err := st.ListCofferKeys(ctx, nil)
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintln(w, "namespace\tkey_id\tedition\tcreated")
	for _, row := range rows {
		if row.Retired.Valid || !row.Active {
			continue // skip inactive/retired keys
		}
		_, _ = fmt.Fprintf(w, "%q\t%x\t%s\t%s\n",
			row.Namespace, row.KeyID, row.LockerEdition, row.Created.UTC().Format(time.RFC3339))
	}
	return nil
}

// confirmRetireKeyID checks typed against the prefix or suffix of oldKeyID hex.
func confirmRetireKeyID(oldKeyID []byte, typed string) error {
	if len(typed) != confirmKeyIDChars {
		return coffer.ErrRetireConfirmMismatch
	}
	hexID := hex.EncodeToString(oldKeyID)
	if len(hexID) < confirmKeyIDChars {
		return coffer.ErrRetireConfirmMismatch
	}
	prefix := hexID[:confirmKeyIDChars]
	suffix := hexID[len(hexID)-confirmKeyIDChars:]
	matchPrefix := subtle.ConstantTimeCompare([]byte(typed), []byte(prefix)) == 1
	matchSuffix := subtle.ConstantTimeCompare([]byte(typed), []byte(suffix)) == 1
	if !matchPrefix && !matchSuffix {
		return coffer.ErrRetireConfirmMismatch
	}
	return nil
}

// lockerFromPEMFile reads a PKCS#8 X25519 private key from path and returns a purser locker.
func lockerFromPEMFile(path string) (purser.Locker, error) {
	pemBytes, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	defer zero(pemBytes)

	block, _ := pem.Decode(pemBytes)
	if block == nil {
		return nil, fmt.Errorf("invalid PEM block in %s", path)
	}
	if block.Type != "PRIVATE KEY" {
		return nil, fmt.Errorf("unexpected PEM type %q in %s", block.Type, path)
	}

	der := append([]byte(nil), block.Bytes...)
	defer zero(der)

	spec, err := purser.NewPKCS8(der, purser.EditionV1)
	if err != nil {
		return nil, err
	}
	return spec.Locker()
}

// liveCofferKeysByNamespace maps each namespace to its live coffer_keys row.
func liveCofferKeysByNamespace(rows []*models.CofferKey) map[string]*models.CofferKey {
	live := make(map[string]*models.CofferKey)
	for _, row := range rows {
		if row.Retired.Valid || !row.Active {
			continue
		}
		live[row.Namespace] = row
	}
	return live
}

// zero clears sensitive byte buffers owned by CLI handlers.
func zero(b []byte) {
	for i := range b {
		b[i] = 0
	}
}

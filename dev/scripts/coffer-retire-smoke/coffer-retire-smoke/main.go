// Command coffer-retire-smoke is a tiny helper for dev/coffer-retire-smoke.sh.
//
// The endeavor CLI has coffer generate and coffer retire, but no command to
// create or read coffer_secrets rows. This program fills that gap for the smoke
// script only: seal a known plaintext with a PKCS#8 PEM key, insert one
// row, then after retire verify decryption and key_id persistence.
//
// Usage (normally invoked by the shell script, not by hand):
//
//	# Insert one secret; prints the new ULID id on stdout.
//	ENDEAVOR_DATABASE_URL='postgres://...' \
//	  COFFER_NAMESPACE='_coffer_retire_smoke-…' \
//	  COFFER_PEM='<base64 from endeavor coffer generate --print-env>' \
//	  go run ./dev/coffer-retire-smoke/coffer-retire-smoke insert
//
//	# After live retire, confirm reseal worked.
//	ENDEAVOR_DATABASE_URL='postgres://...' \
//	  COFFER_NAMESPACE='_coffer_retire_smoke-…' \
//	  COFFER_PEM='<base64 for key #2>' \
//	  COFFER_SECRET_ID='<id from insert>' \
//	  go run ./dev/coffer-retire-smoke/coffer-retire-smoke verify
//
//	# Remove all coffer rows in _coffer_retire_smoke-* namespaces (prior smoke runs).
//	ENDEAVOR_DATABASE_URL='postgres://...' \
//	  go run ./dev/coffer-retire-smoke/coffer-retire-smoke cleanup
//
// Environment:
//
//	ENDEAVOR_DATABASE_URL — required; same DSN as the CLI --register/--no-dry-run paths.
//	COFFER_NAMESPACE      — required; single namespace for keys, secrets, and seal/open.
//	COFFER_PEM            — required; base64 PKCS#8 DER (same format as ENDEAVOR_COFFER_KEYS values).
//	COFFER_SECRET_ID      — required for verify only; ULID string printed by insert.
package main

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"

	"go.rtnl.ai/endeavor/pkg/coffer"
	"go.rtnl.ai/endeavor/pkg/config"
	storev2 "go.rtnl.ai/endeavor/pkg/storev2"
	"go.rtnl.ai/ulid"
)

// usage documents subcommands when argv is wrong.
const usage = `usage: go run ./dev/coffer-retire-smoke/coffer-retire-smoke <insert|verify|cleanup>

  insert  seal "smoke-test-secret" with COFFER_PEM and insert one coffer_secrets row
  verify  after retire, decrypt with COFFER_PEM and check row KeyID matches locker
  cleanup delete coffer_secrets and coffer_keys rows whose namespace matches _coffer_retire_smoke-*`

func main() {
	if len(os.Args) != 2 {
		fatal(usage)
	}
	switch os.Args[1] {
	case "insert":
		runInsert()
	case "verify":
		runVerify()
	case "cleanup":
		runCleanup()
	default:
		fatal(usage)
	}
}

// runInsert opens Postgres, seals a fixed plaintext with the locker from
// COFFER_PEM, and stores it via SecretHold (same path production code uses).
func runInsert() {
	dsn := mustEnv("ENDEAVOR_DATABASE_URL")
	ns := mustEnv("COFFER_NAMESPACE")
	pemKey := mustEnv("COFFER_PEM")

	lck, err := config.CofferKey(pemKey).Locker()
	if err != nil {
		fatal(err)
	}

	st, err := storev2.Open(dsn)
	if err != nil {
		fatal(err)
	}
	defer st.Close()

	ctx := context.Background()
	hold, err := coffer.NewSecretHold(st, nil)
	if err != nil {
		fatal(err)
	}

	// Plaintext is fixed so verify can compare without storing it elsewhere.
	ct, err := lck.Seal(ns, []byte("smoke-test-secret"))
	if err != nil {
		fatal(err)
	}
	id, err := hold.Create(ctx, ns, ct)
	if err != nil {
		fatal(err)
	}
	// Shell script captures this ULID for the retire + verify steps.
	fmt.Println(id)
}

// runVerify proves live retire resealed the row: ciphertext opens with the new
// locker and coffer_secrets.key_id matches the new key material.
func runVerify() {
	dsn := mustEnv("ENDEAVOR_DATABASE_URL")
	ns := mustEnv("COFFER_NAMESPACE")
	pemKey := mustEnv("COFFER_PEM")
	id := mustEnv("COFFER_SECRET_ID")

	lck, err := config.CofferKey(pemKey).Locker()
	if err != nil {
		fatal(err)
	}

	st, err := storev2.Open(dsn)
	if err != nil {
		fatal(err)
	}
	defer st.Close()

	ctx := context.Background()
	hold, err := coffer.NewSecretHold(st, nil)
	if err != nil {
		fatal(err)
	}

	// High-level API: fetch stored ciphertext for namespace + id.
	ct, err := hold.Get(ctx, ns, id)
	if err != nil {
		fatal(err)
	}
	plain, err := lck.Open(ns, ct)
	if err != nil {
		fatal(err)
	}
	if !bytes.Equal(plain, []byte("smoke-test-secret")) {
		fatal("plaintext mismatch after retire")
	}

	// Low-level row check: KeyID column must point at the new locker bytes.
	uid, err := ulid.Parse(id)
	if err != nil {
		fatal(err)
	}
	row, err := st.RetrieveCofferSecret(ctx, ns, uid)
	if err != nil {
		fatal(err)
	}
	if !bytes.Equal(row.KeyID, lck.KeyID()) {
		fatal("secret row key_id does not match new locker")
	}
	fmt.Println("ok")
}

// smokeNamespacePattern matches namespaces from coffer-retire-smoke.sh (regex ~, not LIKE:
// underscores are wildcards in SQL LIKE).
const smokeNamespacePattern = `^_coffer_retire_smoke-`

// runCleanup deletes coffer_secrets and coffer_keys rows for every _coffer_retire_smoke-* namespace.
// Dev-only: uses direct SQL (no DeleteCofferKey store API). Does not touch "" or other namespaces.
func runCleanup() {
	dsn := mustEnv("ENDEAVOR_DATABASE_URL")

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		fatal(err)
	}
	defer db.Close()

	ctx := context.Background()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		fatal(err)
	}
	defer tx.Rollback()

	secrets, err := tx.ExecContext(ctx,
		`DELETE FROM coffer_secrets WHERE namespace ~ $1`, smokeNamespacePattern)
	if err != nil {
		fatal(err)
	}
	keys, err := tx.ExecContext(ctx,
		`DELETE FROM coffer_keys WHERE namespace ~ $1`, smokeNamespacePattern)
	if err != nil {
		fatal(err)
	}
	if err = tx.Commit(); err != nil {
		fatal(err)
	}

	nSecrets, _ := secrets.RowsAffected()
	nKeys, _ := keys.RowsAffected()
	fmt.Printf("deleted %d coffer_secrets and %d coffer_keys rows (namespace ~ %q)\n",
		nSecrets, nKeys, smokeNamespacePattern)
}

// mustEnv exits non-zero when a required environment variable is unset.
func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		fatal(fmt.Sprintf("%s is required", key))
	}
	return v
}

// fatal prints to stderr and exits 1 (matches shell set -e expectations).
func fatal(v any) {
	fmt.Fprintln(os.Stderr, v)
	os.Exit(1)
}

#!/usr/bin/env bash
#=============================================================================
# coffer-retire-smoke.sh — end-to-end happy path for coffer key retirement
#=============================================================================
#
# WHAT THIS DOES
# --------------
# Exercises the operator CLI and pkg/coffer Retire flow against a real Postgres
# database. It is meant for manual/local verification, not CI (no docker guard).
#
#   1. Generate PKCS#8 key #1, register a live coffer_keys row (random namespace).
#   2. Insert one coffer_secrets row sealed with key #1 (via Go helper, same ns).
#   3. Generate PKCS#8 key #2 (PEM file + base64 for verify helper — not registered yet).
#   4. Dry-run retire (--old/--new PEM paths; readonly txn, crypto check, no writes).
#   5. Live retire (--no-dry-run: reseal secret, insert key #2, retire key #1).
#   6. Verify the secret decrypts with key #2 and row key_id was updated.
#   7. Delete all coffer_secrets and coffer_keys rows in _coffer_retire_smoke-* namespaces.
#
# PREREQUISITES
# -------------
#   - Postgres reachable at ENDEAVOR_DATABASE_URL (see .env.template).
#   - Schema migrated (normal docker compose / dev DB).
#   - Each run uses namespace _coffer_retire_smoke-<random> so it does not clash with
#     your default "" key from README setup or other namespaces.
#
# USAGE
# -----
#   From the endeavor repository root:
#
#     export ENDEAVOR_DATABASE_URL="postgres://rotational:theeaglefliesatdawn@localhost:5432/postgres?sslmode=disable"
#     ./dev/scripts/coffer-retire-smoke/coffer-retire-smoke.sh
#
#   Or rely on ENDEAVOR_DATABASE_URL in .env (only that line is read; .env is
#   not sourced wholesale, so odd .env lines cannot break the script):
#
#     ./dev/scripts/coffer-retire-smoke/coffer-retire-smoke.sh
#
#   Cleanup only (no smoke run; removes every _coffer_retire_smoke-* namespace from the DB):
#
#     ./dev/scripts/coffer-retire-smoke/coffer-retire-smoke.sh cleanup
#
#   Optional: ENDEAVOR=/path/to/endeavor binary (default: <repo>/tmp/bin/endeavor).
#
# SUCCESS
# -------
#   Prints "done: coffer retire smoke test passed" and exits 0.
#   Any command failure exits immediately (set -euo pipefail).
#
# SIDE EFFECTS
# ------------
#   Mutates coffer_keys and coffer_secrets in the target database. PEM files
#   are written under a temp dir and removed on exit. Does not touch .env or
#   ENDEAVOR_COFFER_KEYS.
#
# SEE ALSO
# --------
#   README — "Coffer key (local development)" and "Coffer (secret encryption at rest)"
#   dev/scripts/coffer-retire-smoke/coffer-retire-smoke/main.go — insert/verify helper
#=============================================================================

set -euo pipefail

# Repo root (this script lives in dev/scripts/coffer-retire-smoke/, 3 levels below root).
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd)"
cd "$ROOT"

# Path to the small Go helper (no endeavor CLI for secret create/read).
SMOKE_GO="./dev/scripts/coffer-retire-smoke/coffer-retire-smoke"

#-----------------------------------------------------------------------------
# Database URL
#-----------------------------------------------------------------------------
# Retire and --register both need Postgres. Prefer explicit env; fall back to
# a single line from .env without sourcing the whole file.
if [[ -z "${ENDEAVOR_DATABASE_URL:-}" && -f .env ]]; then
	ENDEAVOR_DATABASE_URL="$(grep -E '^ENDEAVOR_DATABASE_URL=' .env | head -1 | cut -d= -f2- | tr -d "'\"")" || true
fi
: "${ENDEAVOR_DATABASE_URL:?set ENDEAVOR_DATABASE_URL or add it to .env}"
export ENDEAVOR_DATABASE_URL

# Guard against accidentally using the placeholder DSN from this script's docs.
if [[ "$ENDEAVOR_DATABASE_URL" == *"user:pass@localhost:6543/endeavor"* ]]; then
	echo "ENDEAVOR_DATABASE_URL appears to be the placeholder value from the script docs." >&2
	echo "Set it to a real DSN (e.g. postgres://rotational:...@localhost:5432/postgres?sslmode=disable)." >&2
	exit 1
fi

if [[ "${1:-}" == "cleanup" ]]; then
	echo "== cleanup _coffer_retire_smoke-* coffer rows =="
	go run "$SMOKE_GO" cleanup
	exit 0
fi

#-----------------------------------------------------------------------------
# Temp workspace (PEM files + key1 stderr metadata); always cleaned up.
#-----------------------------------------------------------------------------
WORKDIR="$(mktemp -d "${TMPDIR:-/tmp}/coffer-retire-smoke.XXXXXX")"
trap 'rm -rf "$WORKDIR"' EXIT

# b64_from_pem prints PKCS#8 DER as one base64 line from PEM body.
b64_from_pem() {
	awk 'BEGIN { inblock=0 }
		/-----BEGIN PRIVATE KEY-----/ { inblock=1; next }
		/-----END PRIVATE KEY-----/ { inblock=0; exit }
		inblock { gsub(/\r/, ""); printf "%s", $0 }' "$1"
	echo
}

#-----------------------------------------------------------------------------
# endeavor binary
#-----------------------------------------------------------------------------
ENDEAVOR="${ENDEAVOR:-$ROOT/tmp/bin/endeavor}"
if [[ ! -x "$ENDEAVOR" ]]; then
	echo "building $ENDEAVOR ..."
	mkdir -p "$(dirname "$ENDEAVOR")"
	go build -o "$ENDEAVOR" ./cmd/endeavor
fi

#-----------------------------------------------------------------------------
# One random namespace for this run (coffer_keys + coffer_secrets + seal/open).
#-----------------------------------------------------------------------------
if command -v openssl >/dev/null 2>&1; then
	COFFER_NAMESPACE="_coffer_retire_smoke-$(openssl rand -hex 8)"
else
	COFFER_NAMESPACE="_coffer_retire_smoke-${RANDOM}${RANDOM}$(date +%s)"
fi
export COFFER_NAMESPACE
echo "namespace=$COFFER_NAMESPACE"

#=============================================================================
# Step 1 — Old key: generate, register, capture base64 + key_id for retire confirm
#=============================================================================
echo "== 1/7 generate + register key (namespace=$COFFER_NAMESPACE) =="
META1="$WORKDIR/key1.meta"
# stderr: key_id=... (parsed below); base64 is taken from the PEM file (not stdout).
if ! "$ENDEAVOR" coffer generate \
	--output "$WORKDIR/key1.pem" \
	--namespace "$COFFER_NAMESPACE" \
	--register \
	2>"$META1"; then
	echo "coffer generate --register failed:" >&2
	cat "$META1" >&2
	exit 1
fi
OLD_PEM="$(b64_from_pem "$WORKDIR/key1.pem")"
OLD_KEY_ID="$(sed -n 's/^key_id=\([^ ]*\) .*/\1/p' "$META1")"
# Retire CLI prompts for first or last 5 hex chars of the retiring key id.
CONFIRM="${OLD_KEY_ID:0:5}"
echo "old key_id=$OLD_KEY_ID (retire confirm: $CONFIRM)"

#=============================================================================
# Step 2 — One secret in the same namespace, sealed with key #1
#=============================================================================
echo "== 2/7 insert secret sealed with key1 =="
SECRET_ID="$(COFFER_PEM="$OLD_PEM" go run "$SMOKE_GO" insert)"
echo "secret_id=$SECRET_ID namespace=$COFFER_NAMESPACE"

#=============================================================================
# Step 3 — New key: PEM file (+ base64 for verify helper; retire uses the PEM paths)
#=============================================================================
echo "== 3/7 generate replacement key (file + base64 for verify) =="
"$ENDEAVOR" coffer generate --output "$WORKDIR/key2.pem"
NEW_PEM="$(b64_from_pem "$WORKDIR/key2.pem")"

#=============================================================================
# Step 4 — Dry-run retire (expect candidates=1, resealed=0, retired=false)
#=============================================================================
echo "== 4/7 dry-run retire =="
printf '%s\n' "$CONFIRM" | "$ENDEAVOR" coffer retire --old "$WORKDIR/key1.pem" --new "$WORKDIR/key2.pem"

#=============================================================================
# Step 5 — Live retire (reseal + new key row + mark old retired)
#=============================================================================
echo "== 5/7 live retire =="
printf '%s\n' "$CONFIRM" | "$ENDEAVOR" coffer retire --old "$WORKDIR/key1.pem" --new "$WORKDIR/key2.pem" --no-dry-run

#=============================================================================
# Step 6 — Post-check: decrypt with key #2, key_id column matches new locker
#=============================================================================
echo "== 6/7 verify secret decrypts with key2 =="
COFFER_PEM="$NEW_PEM" COFFER_SECRET_ID="$SECRET_ID" go run "$SMOKE_GO" verify

#=============================================================================
# Step 7 — Remove this run and any prior _coffer_retire_smoke-* rows (live + retired keys)
#=============================================================================
echo "== 7/7 cleanup _coffer_retire_smoke-* namespaces =="
go run "$SMOKE_GO" cleanup

echo "done: coffer retire smoke test passed"

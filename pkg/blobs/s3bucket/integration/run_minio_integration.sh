#!/usr/bin/env bash
# Happy path: compose up → short wait → integration tests → compose down.
# Safe to run from the repo root or from this directory; cwd does not matter.
set -eo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

REPO_ROOT="${SCRIPT_DIR}"
while [[ ! -f "${REPO_ROOT}/go.mod" && "${REPO_ROOT}" != / ]]; do
	REPO_ROOT="$(dirname "${REPO_ROOT}")"
done
if [[ ! -f "${REPO_ROOT}/go.mod" ]]; then
	echo "run_minio_integration.sh: could not find go.mod above ${SCRIPT_DIR}" >&2
	exit 1
fi

COMPOSE=(docker compose -f "${SCRIPT_DIR}/docker-compose.yaml")

cleanup() { "${COMPOSE[@]}" down; }
trap cleanup EXIT

"${COMPOSE[@]}" up -d
sleep 3

export ENDEAVOR_BLOBS_S3_URI='s3://endeavor-integration/?endpoint=http://127.0.0.1:9000&region=us-east-1&path_style=true'
export AWS_ACCESS_KEY_ID=endeavor
export AWS_SECRET_ACCESS_KEY=endeavordevlocal
export AWS_REGION=us-east-1

cd "${REPO_ROOT}"
go test -tags=integration_s3 -race -v ./pkg/blobs/s3bucket/integration/...

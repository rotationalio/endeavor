#!/bin/sh
set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)
LOG_FILE=${1:-"$ROOT/dev/experiments/gin-contention-results-3x.log"}
BENCHMARK_COUNT=${BENCHMARK_COUNT:-3}
GOCACHE=${GOCACHE:-"$ROOT/.gocache"}
export GOCACHE
mkdir -p "$GOCACHE" "$(dirname -- "$LOG_FILE")"
: > "$LOG_FILE"

run_benchmark() {
	label=$1
	package=$2
	{
		printf '\n===== %s =====\n' "$label"
		date
		(cd "$ROOT" && go test -run '^$' -bench '^BenchmarkRequestReloadMix$' -benchmem -benchtime=10s -count="$BENCHMARK_COUNT" "$package")
	} 2>&1 | tee -a "$LOG_FILE"
}

run_benchmark "Gin atomic pointer" ./dev/experiments/dynamic_gin_routing
run_benchmark "Gin wildcard route" ./dev/experiments/gin_dynamic_route

printf 'Results written to %s\n' "$LOG_FILE"

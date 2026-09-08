#!/bin/sh
set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)
LOG_FILE=${1:-"$ROOT/dev/experiments/workload-results.log"}
INDEPENDENT_TRIALS=3
mkdir -p "$(dirname -- "$LOG_FILE")"
: > "$LOG_FILE"

run_command() {
    label=$1
    shift
    {
        printf '\n===== %s =====\n' "$label"
        date
        (cd "$ROOT" && "$@")
    } 2>&1 | tee -a "$LOG_FILE"
}

run_command "concurrent trial set: 5 x 60s" \
    env \
    COMBINED_WORKLOAD_TRIALS=5 \
    COMBINED_WORKLOAD_DURATION=60s \
    COMBINED_WORKLOAD_RELOADS=5 \
    go run ./dev/experiments/combined_workload

for implementation in \
    ./dev/experiments/dynamic_gin_routing \
    ./dev/experiments/dynamic_gin_routing_rwmutex \
    ./dev/experiments/gin_dynamic_route \
    ./dev/experiments/stdlib_mux_routing
do
    name=$(basename "$implementation")
    trial=1
    while [ "$trial" -le "$INDEPENDENT_TRIALS" ]
do
        run_command "independent: $name trial $trial: 60s" \
            env \
            RUN_ROUTE_WORKLOAD=1 \
            ROUTE_WORKLOAD_DURATION=60s \
            ROUTE_WORKLOAD_RELOADS=5 \
            ROUTE_WORKLOAD_EVENT_LOG=off \
            go test -v "$implementation" -run '^TestWorkload$' -count=1
        trial=$((trial + 1))
    done
done

printf 'Results written to %s\n' "$LOG_FILE"

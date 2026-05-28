#!/bin/sh
set -e
if [ -z "${OTEL_RUN_ID:-}" ]; then
	OTEL_RUN_ID=$(date -u +%Y-%m-%dT%H-%M-%SZ)
	export OTEL_RUN_ID
fi
mkdir -p /tmp/telemetry
exec /otelcol-contrib "$@"

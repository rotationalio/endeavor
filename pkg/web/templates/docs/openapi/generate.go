package openapi

// OpenAPI generation is opt-in because it requires the external yq tool.
//
// Run:
//
//	GENERATE_OPENAPI=1 go generate ./pkg/web/templates/docs/openapi
//
// openapi.yaml is the canonical source. The generated JSON is committed
// because the server serves both formats.
//
//go:generate sh -c "if [ \"${GENERATE_OPENAPI:-}\" = 1 ]; then set -eu; yq -o=json openapi.yaml > openapi.json; fi"

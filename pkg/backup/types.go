package backup

import (
	"context"
	"io"

	"go.opentelemetry.io/otel"
)

// BlobReader loads raw media bytes by URI for archives that include media payloads.
type BlobReader interface {
	Get(ctx context.Context, uri string) (io.ReadCloser, error)
}

// ProgressFn reports coarse-grained backup/restore progress.
type ProgressFn func(stage, table string, current, total int)

var restoreTracer = otel.Tracer("go.rtnl.ai/endeavor/pkg/backup")

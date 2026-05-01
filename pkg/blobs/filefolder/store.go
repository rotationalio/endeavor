package filefolder

import (
	"os"

	"go.opentelemetry.io/otel"
)

const (
	Scheme = "file"

	defaultDirMode  = os.FileMode(0744)
	defaultFileMode = os.FileMode(0644)
)

// tracer instruments blob store operations for this package.
var tracer = otel.Tracer("go.rtnl.ai/endeavor/blobs/filefolder")

// Store keeps blobs as files under one directory on this machine. Paths are
// chosen from the file's SHA-256 hash so the same content always maps to the
// same path. Multiple goroutines may use one Store safely because paths stay
// inside [os.Root].
type Store struct {
	Root *os.Root
}

// Open prepares a blob store that reads and writes only under the given
// directory.
func Open(path string) (_ *Store, err error) {
	var root *os.Root
	if root, err = os.OpenRoot(path); err != nil {
		return nil, err
	}
	return &Store{Root: root}, nil
}

// Close releases resources for this store.
func (s *Store) Close() error {
	if s.Root == nil {
		return nil
	}
	return s.Root.Close()
}

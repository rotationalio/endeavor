package backup

import "io"

// Encryptor wraps backup bytes for future encryption layers (not implemented yet).
type Encryptor interface {
	Wrap(io.Writer) io.WriteCloser
	Unwrap(io.Reader) io.Reader
}

// Noop implements [Encryptor] as a pass-through so callers can depend on the hook today.
//
// TODO: integrate [filippo.io/age](https://github.com/FiloSottile/age)
type Noop struct{}

// Wrap returns w unchanged as an [io.WriteCloser] via [nopWriteCloser].
func (Noop) Wrap(w io.Writer) io.WriteCloser {
	return nopWriteCloser{w}
}

// Unwrap returns r unchanged.
func (Noop) Unwrap(r io.Reader) io.Reader {
	return r
}

// nopWriteCloser wraps an [io.Writer] so [Noop.Wrap] can return an [io.WriteCloser] without buffering.
type nopWriteCloser struct {
	io.Writer
}

// Close is a no-op because the underlying writer is not owned here.
func (nopWriteCloser) Close() error { return nil }

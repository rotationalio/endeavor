package filefolder

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"go.rtnl.ai/ulid"
)

// Read-only, no execute permissions for the files in the folder.
const (
	defaultDirMode  = os.FileMode(0744)
	defaultFileMode = os.FileMode(0644)
)

// Store stores data in a folder on the local filesystem. It is safe for
// concurrent use by multiple goroutines because it uses [os.Root] to access
// the filesystem.
type Store struct {
	Root *os.Root
}

func Open(path string) (_ *Store, err error) {
	var root *os.Root
	if root, err = os.OpenRoot(path); err != nil {
		return nil, err
	}
	return &Store{Root: root}, nil
}

func (s *Store) Close() error {
	if s.Root == nil {
		return nil
	}

	return s.Root.Close()
}

// Puts the data into the root directory under the URI: "file:///[Store.Root]/{YEAR}/{MONTH}/{ULID}"
func (s *Store) Put(ctx context.Context, data []byte) (id ulid.ULID, err error) {
	var path strings.Builder

	now := time.Now()
	fmt.Fprintf(&path, "%d/%02d", now.Year(), now.Month())
	if err = s.Root.MkdirAll(path.String(), defaultDirMode); err != nil && !os.IsExist(err) {
		return ulid.Zero, err
	}

	id = ulid.MakeSecure()
	fmt.Fprintf(&path, "/%s", id.String())
	if err = s.Root.WriteFile(path.String(), data, defaultFileMode); err != nil {
		return ulid.Zero, err
	}

	return id, nil
}

func (s *Store) Get(ctx context.Context, id ulid.ULID) (data []byte, err error) {
	if data, err = s.Root.ReadFile(id.String()); err != nil {
		return nil, err
	}

	return data, nil
}

func (s *Store) Delete(ctx context.Context, id ulid.ULID) (err error) {
	if err = s.Root.Remove(id.String()); err != nil {
		return err
	}

	return nil
}

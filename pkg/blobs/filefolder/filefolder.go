package filefolder

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"strings"
	"time"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/x/dsn"
)

const (
	Scheme          = "file"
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

// Puts the data into the root directory under the URI: "file:///[Store.Root]/{YEAR}/{MONTH}/{SHA256}"
func (s *Store) Put(ctx context.Context, data []byte) (uri string, err error) {
	var path strings.Builder

	now := time.Now()
	fmt.Fprintf(&path, "%d/%02d", now.Year(), now.Month())
	if err = s.Root.MkdirAll(path.String(), defaultDirMode); err != nil && !os.IsExist(err) {
		return "", err
	}

	fmt.Fprintf(&path, "/%x", sha256.Sum256(data))
	if _, err = s.Root.Stat(path.String()); err == nil {
		return "", errors.Join(errors.ErrAlreadyExists, fmt.Errorf("blob already exists at %q", path.String()))
	}

	if err = s.Root.WriteFile(path.String(), data, defaultFileMode); err != nil {
		return "", err
	}

	return fmt.Sprintf("file://%s/%s", s.Root.Name(), path.String()), nil
}

// Get the data from the file at the given URI. Will return an error if the URI
// is not valid for this store.
func (s *Store) Get(ctx context.Context, uri string) (data []byte, err error) {
	var path string
	if path, err = s.filePath(uri); err != nil {
		return nil, err
	}

	if data, err = s.Root.ReadFile(path); err != nil {
		return nil, err
	}

	return data, nil
}

// Delete the file at the given URI. Will return an error if the URI is not
// valid for this store.
func (s *Store) Delete(ctx context.Context, uri string) (err error) {
	var path string
	if path, err = s.filePath(uri); err != nil {
		return err
	}

	if err = s.Root.Remove(path); err != nil {
		return err
	}

	return nil
}

// filePath parses the URI and returns the relative path to the file in the root
// directory, discarding the scheme and host and root path. Will return an error
// if the URI is not valid for this blob store instance.
func (s *Store) filePath(uri string) (relativePath string, err error) {
	var d *dsn.DSN
	if d, err = dsn.Parse(uri); err != nil {
		return "", err
	}

	if d.Provider != Scheme {
		return "", errors.Join(errors.ErrUnknownScheme, fmt.Errorf("unhandled blobs provider %q", d.Provider))
	}

	fullPath := d.Host + "/" + d.Path
	if !strings.HasPrefix(fullPath, s.Root.Name()+"/") {
		return "", errors.Join(errors.ErrUnhandledURI, fmt.Errorf("unhandled blobs filefolder uri %q", uri))
	}

	relativePath = strings.TrimPrefix(fullPath, s.Root.Name()+"/")

	return relativePath, nil
}

package folder

import (
	"context"
	"os"

	"go.rtnl.ai/ulid"
)

// Read-only, no execute permissions for the files in the folder.
const defaultFileMode = os.FileMode(0644)

// FolderBlobStore stores data in a folder on the local filesystem. It is safe
// for concurrent use by multiple goroutines because it uses [os.Root] to access
// the filesystem.
type FolderBlobStore struct {
	Root *os.Root
}

func Open(path string) (_ *FolderBlobStore, err error) {
	var root *os.Root
	if root, err = os.OpenRoot(path); err != nil {
		return nil, err
	}
	return &FolderBlobStore{Root: root}, nil
}

func (s *FolderBlobStore) Close() error {
	if s.Root == nil {
		return nil
	}

	return s.Root.Close()
}

func (s *FolderBlobStore) Put(ctx context.Context, data []byte) (id ulid.ULID, err error) {
	// Generate a unique ID for the blob. Try up to 5 times to avoid collisions.
	for range 5 {
		id = ulid.MakeSecure()
		_, err = s.Root.Stat(id.String())
		if os.IsNotExist(err) {
			break
		}
	}

	if err = s.Root.WriteFile(id.String(), data, defaultFileMode); err != nil {
		return ulid.Zero, err
	}

	return id, nil
}

func (s *FolderBlobStore) Get(ctx context.Context, id ulid.ULID) (data []byte, err error) {
	if data, err = s.Root.ReadFile(id.String()); err != nil {
		return nil, err
	}

	return data, nil
}

func (s *FolderBlobStore) Delete(ctx context.Context, id ulid.ULID) (err error) {
	if err = s.Root.Remove(id.String()); err != nil {
		return err
	}

	return nil
}

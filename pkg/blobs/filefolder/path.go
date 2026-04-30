package filefolder

import (
	"fmt"
	"strings"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/x/dsn"
)

// filePath parses uri and returns the path of the blob relative to the store
// root. It rejects URIs that point outside this store's root directory.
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

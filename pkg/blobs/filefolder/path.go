package filefolder

import (
	"encoding/hex"
	"fmt"
	"strings"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/x/dsn"
)

// relPathFromHex turns a 64-character SHA-256 hex string into the relative
// path xx/yy/<fullhex>. Input may mix letter case; the path always uses
// lowercase hex from the decoded digest.
func relPathFromHex(hexStr string) (string, error) {
	if len(hexStr) != 64 {
		return "", errors.ErrInvalidBlobSHA256Hex
	}
	raw, err := hex.DecodeString(hexStr)
	if err != nil {
		return "", errors.ErrInvalidBlobSHA256Hex
	}
	n := hex.EncodeToString(raw)
	return n[0:2] + "/" + n[2:4] + "/" + n, nil
}

// normalizeSHA256Hex trims surrounding space, checks for 64 hex digits, and
// returns lowercase hex.
func normalizeSHA256Hex(s string) (string, error) {
	s = strings.TrimSpace(s)
	if len(s) != 64 {
		return "", errors.ErrInvalidBlobSHA256Hex
	}
	raw, err := hex.DecodeString(s)
	if err != nil {
		return "", errors.ErrInvalidBlobSHA256Hex
	}
	return hex.EncodeToString(raw), nil
}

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

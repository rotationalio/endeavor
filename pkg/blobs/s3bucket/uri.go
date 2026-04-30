package s3bucket

import (
	"fmt"
	"strings"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/x/dsn"
)

// canonicalURI returns the blob URI for a content key relative to the prefix (xx/yy/hex).
func (s *Store) canonicalURI(relKey string) string {
	relKey = trimSlashes(relKey)
	if s.prefix == "" {
		return fmt.Sprintf("s3://%s/%s", s.bucket, relKey)
	}
	return fmt.Sprintf("s3://%s/%s/%s", s.bucket, s.prefix, relKey)
}

// ObjectKeyFromURI parses uri and returns the full S3 object key for this store
// (bucket and optional prefix must match the store configuration).
func (s *Store) ObjectKeyFromURI(uri string) (string, error) {
	// Parse the input URI using the DSN parser.
	d, err := dsn.Parse(uri)
	if err != nil {
		return "", err
	}

	// Ensure the scheme/provider matches this blobstore (s3).
	if d.Provider != Scheme {
		return "", errors.Join(
			errors.ErrUnknownScheme,
			fmt.Errorf("unhandled blobs provider %q", d.Provider),
		)
	}

	// Ensure the bucket in the URI matches the current store's bucket.
	if d.Host != s.bucket {
		return "", errors.Join(
			errors.ErrUnhandledURI,
			fmt.Errorf("s3 blob uri bucket %q does not match store bucket %q", d.Host, s.bucket),
		)
	}

	// Remove leading/trailing slashes from the path.
	path := strings.Trim(d.Path, "/")

	// If the store has no prefix, the object key is simply the normalized path.
	if s.prefix == "" {
		return path, nil
	}

	// Require the path to be prefixed correctly, or be exactly the prefix itself.
	if !strings.HasPrefix(path, s.prefix+"/") && path != s.prefix {
		return "", errors.Join(errors.ErrUnhandledURI, fmt.Errorf("unhandled s3 blob uri %q", uri))
	}

	return path, nil
}

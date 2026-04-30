package s3bucket_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/blobs/internal/contentpath"
	"go.rtnl.ai/endeavor/pkg/blobs/s3bucket"
	"go.rtnl.ai/endeavor/pkg/blobs/s3bucket/testharness"
	apperrors "go.rtnl.ai/endeavor/pkg/errors"
)

// TestObjectKeyFromURI checks [s3bucket.Store.ObjectKeyFromURI] accepts canonical
// Put URIs for this store (with and without a key prefix) and rejects another bucket host.
func TestObjectKeyFromURI(t *testing.T) {
	fullHex := strings.Repeat("a", 64)
	rel, err := contentpath.RelPathFromHex(fullHex)
	require.NoError(t, err)

	// Without a key prefix, the parsed path must be the same as the URI.
	s := s3bucket.New(testharness.NewMemObjectAPI(), "my-bucket", "")
	uri := fmt.Sprintf("s3://my-bucket/%s", rel)
	key, err := s.ObjectKeyFromURI(uri)
	require.NoError(t, err)
	require.Equal(t, rel, key)

	// With a key prefix, the parsed path must include the prefix.
	s2 := s3bucket.New(testharness.NewMemObjectAPI(), "my-bucket", "prod/blobs")
	uri2 := fmt.Sprintf("s3://my-bucket/prod/blobs/%s", rel)
	k2, err := s2.ObjectKeyFromURI(uri2)
	require.NoError(t, err)
	require.Equal(t, "prod/blobs/"+rel, k2)

	// Wrong bucket host must not match this store.
	_, err = s2.ObjectKeyFromURI("s3://wrong-bucket/" + rel)
	require.Error(t, err)
	require.ErrorIs(t, err, apperrors.ErrUnhandledURI)

	// Path must include the store prefix when a prefix is configured.
	_, err = s2.ObjectKeyFromURI(fmt.Sprintf("s3://my-bucket/%s", rel))
	require.Error(t, err)
	require.ErrorIs(t, err, apperrors.ErrUnhandledURI)

	// Non-s3 scheme is rejected before bucket matching.
	s3only := s3bucket.New(testharness.NewMemObjectAPI(), "my-bucket", "")
	_, err = s3only.ObjectKeyFromURI("file:///tmp/" + rel)
	require.Error(t, err)
	require.ErrorIs(t, err, apperrors.ErrUnknownScheme)
}

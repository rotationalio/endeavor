// Package s3bucket_test exercises [s3bucket.Store] with the in-memory S3 client
// in internal/testharness (error normalization) and URI parsing
// ([s3bucket.Store.ObjectKeyFromURI]).
package s3bucket_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/blobs/s3bucket"
	"go.rtnl.ai/endeavor/pkg/blobs/s3bucket/testharness"
	apperrors "go.rtnl.ai/endeavor/pkg/errors"
)

// TestGetReturnsErrBlobReadFailedOnGetErr asserts Get maps a non-not-found
// GetObject failure to [apperrors.ErrBlobReadFailed] with the stable public message.
func TestGetReturnsErrBlobReadFailedOnGetErr(t *testing.T) {
	mem := testharness.NewMemObjectAPI()
	s := s3bucket.New(mem, "b", "")
	ctx := context.Background()

	uri, err := s.Put(ctx, strings.NewReader("hello"))
	require.NoError(t, err)

	mem.GetErr = errors.New("upstream failure")
	_, err = s.Get(ctx, uri)
	require.ErrorIs(t, err, apperrors.ErrBlobReadFailed)
	require.Equal(t, apperrors.ErrBlobReadFailed.Error(), err.Error())
}

// TestDeleteReturnsErrBlobDeleteFailedOnDeleteErr asserts Delete maps a
// non-not-found DeleteObject failure to [apperrors.ErrBlobDeleteFailed].
func TestDeleteReturnsErrBlobDeleteFailedOnDeleteErr(t *testing.T) {
	mem := testharness.NewMemObjectAPI()
	s := s3bucket.New(mem, "b", "")
	ctx := context.Background()

	uri, err := s.Put(ctx, strings.NewReader("hello"))
	require.NoError(t, err)

	mem.DeleteErr = errors.New("upstream failure")
	err = s.Delete(ctx, uri)
	require.ErrorIs(t, err, apperrors.ErrBlobDeleteFailed)
	require.Equal(t, apperrors.ErrBlobDeleteFailed.Error(), err.Error())
}

// TestPutReturnsRawErrorWhenPutFails checks that Put returns the original
// PutObject error to the caller when storing a new object fails and the object
// does not already exist at the expected location.
func TestPutReturnsRawErrorWhenPutFails(t *testing.T) {
	mem := testharness.NewMemObjectAPI()
	mem.PutErr = errors.New("put denied")
	s := s3bucket.New(mem, "b", "")
	ctx := context.Background()

	_, err := s.Put(ctx, strings.NewReader("hello"))
	require.Error(t, err)
	require.Contains(t, err.Error(), "put denied")
}

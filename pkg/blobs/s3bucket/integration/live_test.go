//go:build integration_s3

// Package integration_test runs live tests against S3-compatible blob storage.
// For local MinIO, run run_minio_integration.sh in this directory, or start
// docker-compose.yaml here and set variables from .env.template. Then:
//
//	go test -tags=integration_s3 -race -v ./pkg/blobs/s3bucket/integration/...
package integration_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	awss3types "github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"
	"github.com/joho/godotenv"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/blobs"
	apperrors "go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/x/dsn"
)

// --- tests ---

// TestLivePutGetDelete runs Put, Get, and Delete against the bucket in
// ENDEAVOR_BLOBS_S3_URI (skipped when unset; see package comment).
func TestLivePutGetDelete(t *testing.T) {
	// Skip test if running in short mode
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	// Load environment variables from .env if present
	_ = godotenv.Load()

	// Get the S3 test URI from environment variable
	uri := strings.TrimSpace(os.Getenv("ENDEAVOR_BLOBS_S3_URI"))
	if uri == "" {
		t.Skip("set ENDEAVOR_BLOBS_S3_URI (see .env.template and run_minio_integration.sh in this directory)")
	}

	// Parse the S3 DSN
	ctx := context.Background()
	parsed, err := dsn.Parse(uri)
	require.NoError(t, err)

	// Extract the bucket name from DSN host
	bucket := strings.TrimSpace(parsed.Host)
	require.NotEmpty(t, bucket, "DSN must include bucket as host (s3://bucket/...)")

	// Ensure the test bucket exists
	require.NoError(t, ensureBucket(ctx, parsed, bucket))

	// Open the blob store using the provided config
	store, err := blobs.Open(blobs.Config{URI: uri})
	require.NoError(t, err)
	t.Cleanup(func() { _ = store.Close() })

	// Define the payload to write
	payload := []byte("integration-s3-blob")

	// Store (Put) the payload in the S3 bucket, receiving a URI
	putURI, err := store.Put(ctx, bytes.NewReader(payload))
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(putURI, "s3://"+bucket+"/"), putURI)

	// Get the stored payload from S3 via the URI
	rc, err := store.Get(ctx, putURI)
	require.NoError(t, err)

	// Read the content and compare with original payload
	got, err := io.ReadAll(rc)
	require.NoError(t, err)
	require.NoError(t, rc.Close())
	require.Equal(t, payload, got)

	// Delete the payload from S3
	require.NoError(t, store.Delete(ctx, putURI))

	// Attempt to Get after deletion should return blob not found
	_, err = store.Get(ctx, putURI)
	require.Error(t, err)
	require.ErrorIs(t, err, apperrors.ErrBlobNotFound)
	require.Equal(t, apperrors.ErrBlobNotFound.Error(), err.Error())

	// --- New logic: Put with GetByHash/DeleteByHash cycle ---

	// Put the payload again to get a new URI
	putURI, err = store.Put(ctx, bytes.NewReader(payload))
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(putURI, "s3://"+bucket+"/"), putURI)

	// GetByHash: retrieve payload by hash (should succeed and equal to original payload)
	hash := sha256.Sum256(payload)
	hashStr := fmt.Sprintf("%x", hash)
	rc, err = store.GetByHash(ctx, hashStr)
	require.NoError(t, err)
	got, err = io.ReadAll(rc)
	require.NoError(t, err)
	require.NoError(t, rc.Close())
	require.Equal(t, payload, got)

	// DeleteByHash: remove the payload by hash
	require.NoError(t, store.DeleteByHash(ctx, hashStr))

	// GetByHash after DeleteByHash should error with ErrBlobNotFound
	_, err = store.GetByHash(ctx, hashStr)
	require.Error(t, err)
	require.ErrorIs(t, err, apperrors.ErrBlobNotFound)
	require.Equal(t, apperrors.ErrBlobNotFound.Error(), err.Error())
}

// --- helpers ---

// ensureBucket creates the bucket if it does not already exist, tolerating
// "already exists" responses from S3-compatible endpoints.
func ensureBucket(ctx context.Context, d *dsn.DSN, bucket string) error {
	region := strings.TrimSpace(d.Options["region"])
	if region == "" {
		region = "us-east-1"
	}
	endpoint := strings.TrimSpace(d.Options["endpoint"])
	profile := strings.TrimSpace(d.Options["profile"])
	usePathStyle := optionBool(d.Options, "path_style", "use_path_style")

	opts := []func(*config.LoadOptions) error{config.WithRegion(region)}
	if profile != "" {
		opts = append(opts, config.WithSharedConfigProfile(profile))
	}
	cfg, err := config.LoadDefaultConfig(ctx, opts...)
	if err != nil {
		return err
	}
	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		if endpoint != "" {
			o.BaseEndpoint = aws.String(strings.TrimRight(endpoint, "/"))
		}
		o.UsePathStyle = usePathStyle
	})

	_, err = client.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: aws.String(bucket)})
	if err == nil {
		return nil
	}
	var ae smithy.APIError
	if errors.As(err, &ae) {
		switch ae.ErrorCode() {
		case "BucketAlreadyOwnedByYou", "BucketAlreadyExists":
			return nil
		}
	}
	// MinIO / some S3 APIs return 409 with different codes; treat as exists.
	if strings.Contains(strings.ToLower(err.Error()), "already own") ||
		strings.Contains(strings.ToLower(err.Error()), "already exists") {
		return nil
	}
	var owned *awss3types.BucketAlreadyOwnedByYou
	if errors.As(err, &owned) {
		return nil
	}
	return err
}

// optionBool returns true if any of keys is present in o with a truthy value.
func optionBool(o dsn.Options, keys ...string) bool {
	for _, k := range keys {
		v := strings.TrimSpace(strings.ToLower(o[k]))
		switch v {
		case "1", "true", "yes", "on":
			return true
		}
	}
	return false
}

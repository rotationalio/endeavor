package s3bucket

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"go.rtnl.ai/endeavor/pkg/blobs/internal/testharness"
)

// ObjectAPI is the subset of S3 operations used by [Store].
type ObjectAPI interface {
	HeadObject(ctx context.Context, params *s3.HeadObjectInput, optFns ...func(*s3.Options)) (*s3.HeadObjectOutput, error)
	PutObject(ctx context.Context, params *s3.PutObjectInput, optFns ...func(*s3.Options)) (*s3.PutObjectOutput, error)
	GetObject(ctx context.Context, params *s3.GetObjectInput, optFns ...func(*s3.Options)) (*s3.GetObjectOutput, error)
	DeleteObject(ctx context.Context, params *s3.DeleteObjectInput, optFns ...func(*s3.Options)) (*s3.DeleteObjectOutput, error)
}

// Ensures [ObjectAPI] is implemented by [s3.Client].
var _ ObjectAPI = (*s3.Client)(nil)

// Ensures [ObjectAPI] is implemented by [testharness.MemObjectAPI].
var _ ObjectAPI = (*testharness.MemObjectAPI)(nil)

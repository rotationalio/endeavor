// Package testharness provides shared test doubles for pkg/blobs (in-memory S3
// client, etc.).
package testharness

import (
	"bytes"
	"context"
	"io"
	"sync"

	"github.com/aws/aws-sdk-go-v2/aws"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"
	awss3types "github.com/aws/aws-sdk-go-v2/service/s3/types"
)

// MemObjectAPI is an in-memory stand-in for the S3 operations used by
// s3bucket.Store (HeadObject, PutObject, GetObject, DeleteObject). Keys in
// Blobs are "bucket/key". Optional *Err fields inject failures for specific
// methods.
type MemObjectAPI struct {
	mu sync.Mutex

	// Blobs maps "bucket/key" to object bytes.
	Blobs map[string][]byte

	// If non-nil, the corresponding method returns this error (after any earlier checks).
	HeadErr   error
	GetErr    error
	PutErr    error
	DeleteErr error
}

// NewMemObjectAPI returns an empty in-memory API.
func NewMemObjectAPI() *MemObjectAPI {
	return &MemObjectAPI{Blobs: make(map[string][]byte)}
}

func (m *MemObjectAPI) memKey(bucket, key string) string {
	return bucket + "/" + key
}

func (m *MemObjectAPI) HeadObject(ctx context.Context, params *awss3.HeadObjectInput, optFns ...func(*awss3.Options)) (*awss3.HeadObjectOutput, error) {
	_ = ctx
	_ = optFns
	if m.HeadErr != nil {
		return nil, m.HeadErr
	}
	bucket := aws.ToString(params.Bucket)
	key := aws.ToString(params.Key)
	mk := m.memKey(bucket, key)

	m.mu.Lock()
	_, ok := m.Blobs[mk]
	m.mu.Unlock()

	if !ok {
		return nil, &awss3types.NotFound{}
	}
	return &awss3.HeadObjectOutput{}, nil
}

func (m *MemObjectAPI) PutObject(ctx context.Context, params *awss3.PutObjectInput, optFns ...func(*awss3.Options)) (*awss3.PutObjectOutput, error) {
	_ = ctx
	_ = optFns
	if m.PutErr != nil {
		return nil, m.PutErr
	}
	bucket := aws.ToString(params.Bucket)
	key := aws.ToString(params.Key)
	data, err := io.ReadAll(params.Body)
	if err != nil {
		return nil, err
	}
	mk := m.memKey(bucket, key)

	m.mu.Lock()
	m.Blobs[mk] = data
	m.mu.Unlock()

	return &awss3.PutObjectOutput{}, nil
}

func (m *MemObjectAPI) GetObject(ctx context.Context, params *awss3.GetObjectInput, optFns ...func(*awss3.Options)) (*awss3.GetObjectOutput, error) {
	_ = ctx
	_ = optFns
	if m.GetErr != nil {
		return nil, m.GetErr
	}
	bucket := aws.ToString(params.Bucket)
	key := aws.ToString(params.Key)
	mk := m.memKey(bucket, key)

	m.mu.Lock()
	data, ok := m.Blobs[mk]
	m.mu.Unlock()

	if !ok {
		return nil, &awss3types.NoSuchKey{}
	}
	n := int64(len(data))
	return &awss3.GetObjectOutput{
		Body:          io.NopCloser(bytes.NewReader(data)),
		ContentLength: &n,
	}, nil
}

func (m *MemObjectAPI) DeleteObject(ctx context.Context, params *awss3.DeleteObjectInput, optFns ...func(*awss3.Options)) (*awss3.DeleteObjectOutput, error) {
	_ = ctx
	_ = optFns
	if m.DeleteErr != nil {
		return nil, m.DeleteErr
	}
	bucket := aws.ToString(params.Bucket)
	key := aws.ToString(params.Key)
	mk := m.memKey(bucket, key)

	m.mu.Lock()
	delete(m.Blobs, mk)
	m.mu.Unlock()

	return &awss3.DeleteObjectOutput{}, nil
}

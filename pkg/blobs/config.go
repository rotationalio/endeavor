package blobs

import (
	"go.rtnl.ai/confire"
	"go.rtnl.ai/endeavor/pkg/blobs/s3bucket"
)

// Config defines the blob storage backend. [Open] parses [Config.URI] and returns the appropriate
// [Store] implementation (filefolder, s3bucket, or mock) based on the URI scheme.
//
// S3-compatible URIs follow this format:
//
//	s3://bucket[/prefix]?region=...&endpoint=...&path_style=true&profile=...
//
// S3 credentials are resolved via the AWS SDK default chain, using env vars like
// AWS_ACCESS_KEY_ID, AWS_SECRET_ACCESS_KEY, AWS_SESSION_TOKEN, and AWS_PROFILE
// (plus config files, IAM roles, etc.). Provider order can be set via env vars
// or URI query parameters.
//
// Example [Config.URI] values:
//   - AWS S3:
//     s3://my-bucket/prefix?region=us-west-2
//   - MinIO:
//     s3://my-bucket/prefix?endpoint=http://localhost:9000&region=us-east-1&path_style=true
//   - Cloudflare R2:
//     s3://my-bucket/prefix?endpoint=https://<account_id>.r2.cloudflarestorage.com&region=auto
//   - Local directory backend:
//     file:///absolute/path
//   - Mock for testing:
//     mock://
type Config struct {
	URI           string                     `default:"file:///blobs" desc:"blob store URI (see config doc for examples)"`
	Compatability s3bucket.CompatabilityType `default:"default" desc:"s3 compatability type; enables service-specific compatability configs (default, gcs)"`
}

func (c *Config) Validate() (err error) {
	if c.URI == "" {
		err = confire.Join(err, confire.Required("blobs", "uri"))
	}
	return err
}

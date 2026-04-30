package s3bucket

import (
	"errors"
	"strings"

	awss3types "github.com/aws/aws-sdk-go-v2/service/s3/types"
	smithy "github.com/aws/smithy-go"
)

// isNotFound reports whether err indicates the object does not exist, including
// typed S3 errors, smithy API codes, and weak compatibility heuristics.
func isNotFound(err error) bool {
	if err == nil {
		return false
	}
	var nf *awss3types.NotFound
	if errors.As(err, &nf) {
		return true
	}
	var nsk *awss3types.NoSuchKey
	if errors.As(err, &nsk) {
		return true
	}
	var apiErr smithy.APIError
	if errors.As(err, &apiErr) {
		switch apiErr.ErrorCode() {
		case "NotFound", "NoSuchKey":
			return true
		}
	}

	// Some S3-compatible endpoints return generic 404 bodies.
	if strings.Contains(strings.ToLower(err.Error()), "not found") ||
		strings.Contains(strings.ToLower(err.Error()), "nosuchkey") {
		return true
	}
	return false
}

// isPreconditionFailed reports whether err is a conditional Put failure (e.g.
// object already exists when using If-None-Match).
func isPreconditionFailed(err error) bool {
	if err == nil {
		return false
	}
	var apiErr smithy.APIError
	if errors.As(err, &apiErr) {
		return apiErr.ErrorCode() == "PreconditionFailed"
	}
	return false
}

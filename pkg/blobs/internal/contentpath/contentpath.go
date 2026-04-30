// Package contentpath maps SHA-256 hex digests to content-addressed relative paths
// shared by blob backends (e.g. filefolder, s3bucket).
package contentpath

import (
	"encoding/hex"
	"strings"

	"go.rtnl.ai/endeavor/pkg/errors"
)

// RelPathFromHex turns a 64-character SHA-256 hex string into the relative path
// xx/yy/<fullhex>. Input may mix letter case; the path always uses lowercase hex
// from the decoded digest.
func RelPathFromHex(hexStr string) (string, error) {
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

// NormalizeSHA256Hex trims surrounding space, checks for 64 hex digits, and
// returns lowercase hex.
func NormalizeSHA256Hex(s string) (string, error) {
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

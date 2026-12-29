package requisition

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/mime"
)

//=============================================================================
// Portable Types
//=============================================================================

// TestCaseComplete is a portable projection of a test case, its latest version,
// and attachment metadata. IDs are omitted; import creates fresh store rows.
type TestCaseComplete struct {
	Title       string       `yaml:"title"`
	Description string       `yaml:"description,omitempty"`
	Version     int          `yaml:"version"`
	Context     any          `yaml:"context,omitempty"`
	ContextType string       `yaml:"context_type,omitempty"`
	Attachments []Attachment `yaml:"attachments,omitempty"`
}

// Attachment describes one media file that sits beside testcase.yaml in the archive.
type Attachment struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description,omitempty"`
	ContentType string `yaml:"content_type"`
	FileSize    int64  `yaml:"file_size"`
	Checksum    string `yaml:"checksum"`
}

//=============================================================================
// Export Projection
//=============================================================================

func exportTestCaseComplete(tc *models.TestCase, version *models.TestCaseVersion, mediaRows []*models.Media) TestCaseComplete {
	out := TestCaseComplete{
		Title:   tc.Title,
		Version: version.Version,
	}
	if tc.Description.Valid {
		out.Description = tc.Description.String
	}
	if version.Context.Valid {
		out.Context = exportContext(string(version.Context.JSONB), string(version.ContextType))
	}
	if version.ContextType != "" {
		out.ContextType = string(version.ContextType)
	}
	for _, row := range mediaRows {
		att := Attachment{
			Name:        row.Name,
			ContentType: row.ContentType.String(),
			FileSize:    row.FileSize,
			Checksum:    hex.EncodeToString(row.Checksum),
		}
		if row.Description.Valid {
			att.Description = row.Description.String
		}
		out.Attachments = append(out.Attachments, att)
	}
	return out
}

func exportContext(raw, contextType string) any {
	if raw == "" {
		return nil
	}
	if contextType == "application/json" || contextType == "application/ld+json" {
		var v any
		if json.Unmarshal([]byte(raw), &v) == nil {
			return v
		}
	}
	return raw
}

//=============================================================================
// Import Projection
//=============================================================================

func importTestCase(row TestCaseComplete) *models.TestCase {
	out := &models.TestCase{Title: row.Title}
	if row.Description != "" {
		out.Description = sql.NullString{String: row.Description, Valid: true}
	}
	return out
}

func importTestCaseVersion(testCaseID ulid.ULID, row TestCaseComplete) (*models.TestCaseVersion, error) {
	contextType := row.ContextType
	if contextType == "" {
		contextType = string(mime.ApplicationJSON)
	}

	out := &models.TestCaseVersion{
		TestCaseID:  testCaseID,
		Version:     row.Version,
		ContextType: mime.Type(contextType),
	}
	if row.Version == 0 {
		out.Version = models.InitialTestCaseVersion
	}

	if row.Context != nil {
		contextJSON, err := marshalContext(row.Context)
		if err != nil {
			return nil, err
		}
		out.Context = fields.NullJSONB{JSONB: fields.JSONB(contextJSON), Valid: true}
	}
	return out, nil
}

func importMedia(row Attachment, data []byte) (*models.Media, error) {
	sum := sha256.Sum256(data)
	out := &models.Media{
		Name:        row.Name,
		ContentType: mime.Type(row.ContentType),
		FileSize:    int64(len(data)),
		Checksum:    sum[:],
	}
	if row.Description != "" {
		out.Description = sql.NullString{String: row.Description, Valid: true}
	}
	if row.Checksum != "" {
		checksum, err := hex.DecodeString(row.Checksum)
		if err != nil {
			return nil, err
		}
		out.Checksum = checksum
	}
	if out.ContentType == "" {
		out.ContentType = mime.DetectType(data)
	}
	return out, nil
}

func marshalContext(v any) (string, error) {
	switch x := v.(type) {
	case string:
		return x, nil
	default:
		b, err := json.Marshal(x)
		if err != nil {
			return "", err
		}
		return string(b), nil
	}
}

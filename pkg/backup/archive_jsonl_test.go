package backup

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/backup/archivev1"
)

func TestDecodeV1TableJSONL_acceptsUnsuffixedTableName(t *testing.T) {
	t.Parallel()

	row := archivev1.User{
		Name:  "Archive User",
		Email: "archive@example.com",
	}
	model, err := json.Marshal(row)
	require.NoError(t, err)
	line, err := json.Marshal(jsonlEnvelope{
		Type:    "users",
		Version: archivev1.Version,
		Model:   model,
	})
	require.NoError(t, err)

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("data/users.jsonl")
	require.NoError(t, err)
	_, err = w.Write(append(line, '\n'))
	require.NoError(t, err)
	require.NoError(t, zw.Close())

	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	require.NoError(t, err)

	rows, err := decodeV1TableJSONL(zr, "users_v1", &Manifest{ModelVersion: archivev1.Version})
	require.NoError(t, err)
	require.Len(t, rows, 1)
	got, ok := rows[0].(*archivev1.User)
	require.True(t, ok)
	require.Equal(t, row.Email, got.Email)
}

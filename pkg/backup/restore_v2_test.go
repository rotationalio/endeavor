package backup_test

import (
	"bytes"
	"context"
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/ulid"

	"go.rtnl.ai/endeavor/pkg/backup"
	v1models "go.rtnl.ai/endeavor/pkg/store/models"
	storev2 "go.rtnl.ai/endeavor/pkg/storev2"
)

// TestRestorerV2RunUsersOnlyArchive validates v1 users_v1 -> v2 users insertion.
func TestRestorerV2RunUsersOnlyArchive(t *testing.T) {
	ctx := context.Background()
	ts := time.Date(2026, 7, 7, 10, 0, 0, 0, time.UTC)
	userID := ulid.MustParse("01JZGMN9P83Q8WY4QW7PZ08E5D")

	user := v1models.User{
		BaseModel: v1models.BaseModel{
			ID:       userID,
			Created:  ts,
			Modified: ts,
		},
		Name:  "Ada Lovelace",
		Email: "ada@example.com",
	}

	raw, err := json.Marshal(&user)
	require.NoError(t, err)

	mf := manifestAllEmptyTables(t, 14)
	line := jsonlLine("users_v1", v1models.Version, string(raw))
	mf.Tables["users_v1"] = backup.TableEntry{Rows: 1, SHA256: jsonlRecordHash(line)}
	mf.ArchiveSHA256 = archiveSHA256FromTableHashes(t, tableHashesForManifest(mf))

	archive := writeEndbZip(t, mf, map[string][]byte{
		"data/users_v1.jsonl": line,
	})

	dsn := sqliteDSN(t)
	st, err := storev2.Open(dsn)
	require.NoError(t, err)
	defer st.Close()

	r := backup.RestorerV2{Store: st}
	rep, err := r.Run(ctx, bytes.NewReader(archive), int64(len(archive)))
	require.NoError(t, err)
	require.NotNil(t, rep)
	require.True(t, rep.OK)

	got, err := st.RetrieveUser(ctx, userID)
	require.NoError(t, err)
	require.Equal(t, user.Name, got.Name)
	require.Equal(t, user.Email, got.Email)
}

// TestRestorerV2RunLLMDryRun verifies llms_v1 translation succeeds during dry-run.
func TestRestorerV2RunLLMDryRun(t *testing.T) {
	ctx := context.Background()
	ts := time.Date(2026, 7, 7, 10, 0, 0, 0, time.UTC)
	modelID := ulid.MustParse("01JZGMN9P83Q8WY4QW7PZ08E5E")

	llm := v1models.LLM{
		BaseModel: v1models.BaseModel{
			ID:       modelID,
			Created:  ts,
			Modified: ts,
		},
		Name:     "gpt-legacy",
		Slug:     "gpt-legacy",
		Endpoint: "https://example.invalid",
	}

	raw, err := json.Marshal(&llm)
	require.NoError(t, err)

	mf := manifestAllEmptyTables(t, 14)
	line := jsonlLine("llms_v1", v1models.Version, string(raw))
	mf.Tables["llms_v1"] = backup.TableEntry{Rows: 1, SHA256: jsonlRecordHash(line)}
	mf.ArchiveSHA256 = archiveSHA256FromTableHashes(t, tableHashesForManifest(mf))

	archive := writeEndbZip(t, mf, map[string][]byte{
		"data/llms_v1.jsonl": line,
	})

	dsn := sqliteDSN(t)
	st, err := storev2.Open(dsn)
	require.NoError(t, err)
	defer st.Close()

	r := backup.RestorerV2{
		Store:  st,
		DryRun: true,
	}
	_, err = r.Run(ctx, bytes.NewReader(archive), int64(len(archive)))
	require.NoError(t, err)
}

func sqliteDSN(t *testing.T) string {
	t.Helper()
	return "sqlite3:///" + filepath.ToSlash(filepath.Join(t.TempDir(), "store.db"))
}

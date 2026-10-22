// Command seed-requisition-testcases inserts dev test cases for requisition ZIP export/import testing.
//
// Usage:
//
//	ENDEAVOR_DATABASE_URL='postgres://...' \
//	ENDEAVOR_BLOBS_URI='file:///path/to/blobs' \
//	go run ./dev/scripts/seed-requisition-testcases
//
// Re-running replaces any prior rows with the same titles.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"go.rtnl.ai/endeavor/pkg/blobs"
	"go.rtnl.ai/endeavor/pkg/requisition"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

const (
	singleTitle = "Requisition Dev Single"
	multiAlpha  = "Requisition Dev Multi Alpha"
	multiBeta   = "Requisition Dev Multi Beta"
)

func main() {
	dsn := mustEnv("ENDEAVOR_DATABASE_URL")
	blobsURI := os.Getenv("ENDEAVOR_BLOBS_URI")
	if blobsURI == "" {
		blobsURI = "file://./tmp/endeavor/blobs"
	}

	root := repoRoot()
	promptTXT := []byte("Write a haiku about distributed systems.\n")
	paramsJSON := []byte(`{
  "temperature": 0.2,
  "max_tokens": 128,
  "tags": ["dev", "requisition"]
}`)
	videoMP4, err := os.ReadFile(filepath.Join(root, "dev/cdn/videos/docs/test_cases/add-test-case.mp4"))
	if err != nil {
		fatal(err)
	}

	st, err := store.Open(dsn)
	if err != nil {
		fatal(err)
	}
	defer st.Close()

	blobStore, err := blobs.Open(blobs.Config{URI: blobsURI})
	if err != nil {
		fatal(err)
	}
	defer blobStore.Close()

	ctx := context.Background()
	svc := requisition.Open(st, blobStore)

	for _, title := range []string{singleTitle, multiAlpha, multiBeta} {
		if err := deleteTestCaseByTitle(ctx, st, title); err != nil {
			fatal(err)
		}
	}

	single := &requisition.TestCaseCrate{
		Cases: []requisition.CrateTestCase{
			{
				Slug: "requisition-dev-single",
				Case: requisition.TestCaseComplete{
					Title:       singleTitle,
					Description: "Single-case flat ZIP export fixture for local dev.",
					Version:     1,
					Context: map[string]any{
						"prompt":  "Summarize why round-trip exports matter.",
						"params":  map[string]any{"temperature": 0.2, "max_tokens": 128},
						"fixture": true,
					},
					ContextType: "application/json",
					Attachments: []requisition.Attachment{
						attachment("prompt.txt", "text/plain", promptTXT),
						attachment("params.json", "application/json", paramsJSON),
					},
				},
				Files: map[string][]byte{
					"prompt.txt":  promptTXT,
					"params.json": paramsJSON,
				},
			},
		},
	}

	multi := &requisition.TestCaseCrate{
		Cases: []requisition.CrateTestCase{
			{
				Slug: "requisition-dev-multi-alpha",
				Case: requisition.TestCaseComplete{
					Title:       multiAlpha,
					Description: "First case in a multi-case ZIP export fixture.",
					Version:     1,
					Context: map[string]any{
						"prompt": "Compare JSON and plain-text attachments in one testcase.",
						"meta":   map[string]any{"lane": "alpha", "attachments": 2},
					},
					ContextType: "application/json",
					Attachments: []requisition.Attachment{
						attachment("notes.txt", "text/plain", []byte("Alpha notes: export should preserve this text file.\n")),
						attachment("config.json", "application/json", []byte(`{"lane":"alpha","enabled":true}`)),
					},
				},
				Files: map[string][]byte{
					"notes.txt":   []byte("Alpha notes: export should preserve this text file.\n"),
					"config.json": []byte(`{"lane":"alpha","enabled":true}`),
				},
			},
			{
				Slug: "requisition-dev-multi-beta",
				Case: requisition.TestCaseComplete{
					Title:       multiBeta,
					Description: "Second case with a repo video attachment.",
					Version:     1,
					Context: map[string]any{
						"prompt": "Describe what happens in the attached demo video.",
						"meta":   map[string]any{"lane": "beta", "media": "video/mp4"},
					},
					ContextType: "application/json",
					Attachments: []requisition.Attachment{
						attachment("add-test-case.mp4", "video/mp4", videoMP4),
					},
				},
				Files: map[string][]byte{
					"add-test-case.mp4": videoMP4,
				},
			},
		},
	}

	if err := svc.ImportTestCases(ctx, single); err != nil {
		fatal(err)
	}
	if err := svc.ImportTestCases(ctx, multi); err != nil {
		fatal(err)
	}

	singleID, err := testCaseIDByTitle(ctx, st, singleTitle)
	if err != nil {
		fatal(err)
	}
	alphaID, err := testCaseIDByTitle(ctx, st, multiAlpha)
	if err != nil {
		fatal(err)
	}
	betaID, err := testCaseIDByTitle(ctx, st, multiBeta)
	if err != nil {
		fatal(err)
	}

	base := os.Getenv("ENDEAVOR_ORIGIN")
	if base == "" {
		base = "http://localhost:8000"
	}
	authOrigin := os.Getenv("ENDEAVOR_AUTH_ORIGIN")
	if authOrigin == "" {
		authOrigin = "http://localhost:8888"
	}
	authOrigin = strings.TrimRight(authOrigin, "/")

	fmt.Println("Seeded requisition dev test cases:")
	fmt.Printf("  %s  %s\n", singleID, singleTitle)
	fmt.Printf("  %s  %s\n", alphaID, multiAlpha)
	fmt.Printf("  %s  %s\n", betaID, multiBeta)
	fmt.Println()
	fmt.Println("Copy and run this block:")
	fmt.Println()
	fmt.Println("set -a && source .env && set +a")
	fmt.Println()
	fmt.Printf("export ENDEAVOR_ACCESS_TOKEN=$(curl -sf -X POST '%s/v1/authenticate' \\\n", authOrigin)
	fmt.Println("  -H 'Content-Type: application/json' \\")
	fmt.Println(`  -d "{\"client_id\":\"$ENDEAVOR_CLIENT_ID\",\"client_secret\":\"$ENDEAVOR_CLIENT_SECRET\"}" \`)
	fmt.Println(`  | python3 -c "import sys,json; print(json.load(sys.stdin)['access_token'])")`)
	fmt.Println()
	fmt.Println("# single-case ZIP (flat layout)")
	fmt.Printf("curl -f -X POST '%s/v2/testcases/download?testcases=%s' \\\n", base, singleID)
	fmt.Println("  -H \"Authorization: Bearer $ENDEAVOR_ACCESS_TOKEN\" \\")
	fmt.Println("  -o requisition-dev-single.zip")
	fmt.Println()
	fmt.Println("# multi-case ZIP (folder layout)")
	fmt.Printf("curl -f -X POST '%s/v2/testcases/download?testcases=%s&testcases=%s' \\\n", base, alphaID, betaID)
	fmt.Println("  -H \"Authorization: Bearer $ENDEAVOR_ACCESS_TOKEN\" \\")
	fmt.Println("  -o requisition-dev-multi.zip")
}

func attachment(name, contentType string, data []byte) requisition.Attachment {
	sum := sha256.Sum256(data)
	return requisition.Attachment{
		Name:        name,
		ContentType: contentType,
		FileSize:    int64(len(data)),
		Checksum:    hex.EncodeToString(sum[:]),
	}
}

func deleteTestCaseByTitle(ctx context.Context, st *store.Store, title string) error {
	rows, err := st.ListTestCases(ctx, filter.Where("title", filter.Eq, title))
	if err != nil {
		return err
	}
	for _, row := range rows {
		if err := st.DeleteTestCase(ctx, row.ID); err != nil {
			return err
		}
	}
	return nil
}

func testCaseIDByTitle(ctx context.Context, st *store.Store, title string) (ulid.ULID, error) {
	rows, err := st.ListTestCases(ctx, filter.Where("title", filter.Eq, title))
	if err != nil {
		return ulid.ULID{}, err
	}
	if len(rows) != 1 {
		return ulid.ULID{}, fmt.Errorf("expected 1 test case titled %q, found %d", title, len(rows))
	}
	return rows[0].ID, nil
}

func repoRoot() string {
	wd, err := os.Getwd()
	if err != nil {
		fatal(err)
	}
	for dir := wd; ; dir = filepath.Dir(dir) {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		if dir == filepath.Dir(dir) {
			break
		}
	}
	fatal("could not find repository root (go.mod)")
	return ""
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		fatal(fmt.Sprintf("%s is required", key))
	}
	return v
}

func fatal(v any) {
	fmt.Fprintln(os.Stderr, v)
	os.Exit(1)
}

package beacon_test

import (
	"archive/zip"
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/gyro/execution"
	"go.rtnl.ai/endeavor/pkg/internal/beacon"
	"go.rtnl.ai/horizon/archive"
	"go.rtnl.ai/horizon/metadata"
	"go.rtnl.ai/horizon/prompts"
	"go.rtnl.ai/horizon/prompts/templates"
	"go.rtnl.ai/horizon/schema"
	"go.rtnl.ai/horizon/task"
)

// Verifies route loading and policy assignment.
func TestLoadTaskArchiveStampsUsageOnly(t *testing.T) {
	path := writeTaskArchive(t, taskFixture("compass/example"))
	loaded, err := beacon.LoadTaskArchive(path)
	require.NoError(t, err)
	require.Len(t, loaded.Tasks, 1)
	require.Equal(t, "compass/example", loaded.Tasks["compass/example"].Slug)
	require.Equal(t, string(execution.UsageOnly), loaded.Tasks["compass/example"].Metadata[execution.MetadataKey])
	require.Equal(t, "preserved", loaded.Tasks["compass/example"].Metadata["source"])

	valid, err := beacon.ZipOKForTest(path)
	require.NoError(t, err)
	require.True(t, valid)
}

// Verifies every Compass task receives the client route namespace "compass",
// while normalized or already-prefixed slugs do not add it twice.
func TestLoadTaskArchiveCompassRoutes(t *testing.T) {
	for _, tc := range []struct {
		slug  string
		route string
	}{
		// Bare task slugs receive the Compass namespace expected by the client.
		{"domain-extraction", "compass/domain-extraction"},
		// Whitespace and boundary slashes are normalized before prefixing.
		{" /domain-extraction/ ", "compass/domain-extraction"},
		// Already-prefixed slugs do not receive a second namespace.
		{"compass/domain-extraction", "compass/domain-extraction"},
		// Normalization also applies before detecting an existing prefix.
		{" /compass/domain-extraction/ ", "compass/domain-extraction"},
	} {
		t.Run(tc.slug, func(t *testing.T) {
			// Build a real archive with the slug supplied by the fixture service.
			path := writeTaskArchive(t, taskFixture(tc.slug))

			// Load through the same path used at server startup and refresh.
			loaded, err := beacon.LoadTaskArchive(path)
			require.NoError(t, err)

			// Namespace the route without altering task identity or execution policy.
			require.Len(t, loaded.Tasks, 1)
			tsk, ok := loaded.Tasks[tc.route]
			require.True(t, ok, "expected route %q, got %v", tc.route, loaded.Tasks)
			require.Equal(t, tc.slug, tsk.Slug)
			require.Equal(t, string(execution.UsageOnly), tsk.Metadata[execution.MetadataKey])
		})
	}
}

// Ensures bare and prefixed slugs cannot silently overwrite each other after
// route normalization.
func TestLoadTaskArchiveRejectsNamespacedRouteCollisions(t *testing.T) {
	// Both tasks resolve to the same public Compass endpoint.
	path := writeTaskArchive(t, taskFixture("domain-extraction"), taskFixture("compass/domain-extraction"))

	// Attempt to load the complete archive, as publication would require.
	loaded, err := beacon.LoadTaskArchive(path)

	// Reject the ambiguous archive rather than returning a partial task map.
	require.ErrorContains(t, err, `duplicate task route "compass/domain-extraction"`)
	require.Nil(t, loaded)
}

// Invalid tasks must reject the archive without publishing a partial task set.
func TestLoadTaskArchiveRejectsInvalidTask(t *testing.T) {
	for _, field := range []string{"model slug", "output configuration", "prompts"} {
		t.Run("missing "+field, func(t *testing.T) {
			tsk := taskFixture("invalid")
			switch field {

			case "model slug":
				tsk.Model.Slug = " "
			case "output configuration":
				tsk.Output = nil
			case "prompts":
				tsk.Prompts = nil
			}

			// Keep a valid task first to catch accidental partial publication.
			path := writeRawTaskArchive(t,
				`{"tasks":[{"slug":"valid","path":"tasks/valid.json"},{"slug":"invalid","path":"tasks/invalid.json"}]}`,
				map[string][]byte{"tasks/valid.json": mustJSON(t, taskFixture("valid")), "tasks/invalid.json": mustJSON(t, tsk)},
			)
			tasks, err := beacon.LoadTaskArchive(path)
			require.ErrorContains(t, err, "task "+field)
			require.Nil(t, tasks)

			valid, err := beacon.ZipOKForTest(path)
			require.Error(t, err)
			require.False(t, valid)
		})
	}
}

// Verifies normalized route collisions fail.
func TestLoadTaskArchiveRejectsDuplicateRoutes(t *testing.T) {
	first, err := json.Marshal(taskFixture("same"))
	require.NoError(t, err)
	second, err := json.Marshal(taskFixture("/same/"))
	require.NoError(t, err)
	path := writeRawTaskArchive(t,
		`{"tasks":[{"slug":"same","path":"tasks/first.json"},{"slug":"/same/","path":"tasks/second.json"}]}`,
		map[string][]byte{"tasks/first.json": first, "tasks/second.json": second},
	)

	_, err = beacon.LoadTaskArchive(path)
	require.ErrorContains(t, err, "duplicate task route")
}

// Verifies missing task files are reported after iteration.
func TestLoadTaskArchiveReportsIteratorErrors(t *testing.T) {
	path := writeRawTaskArchive(t,
		`{"tasks":[{"slug":"first","path":"tasks/first.json"},{"slug":"missing","path":"tasks/missing.json"}]}`,
		map[string][]byte{"tasks/first.json": mustJSON(t, taskFixture("first"))},
	)

	_, err := beacon.LoadTaskArchive(path)
	require.ErrorContains(t, err, "read")
}

// taskFixture returns a task with the fields required for archive loading.
func taskFixture(slug string) *task.Task {
	return &task.Task{
		Slug:    slug,
		Model:   task.Model{Slug: "provider/model"},
		Output:  &schema.Output{},
		Prompts: templates.Templates{&templates.Template{Role: prompts.RoleUser, Content: "Run task."}},
		Metadata: metadata.Metadata{
			execution.MetadataKey: string(execution.Release),
			"source":              "preserved",
		},
	}
}

// writeTaskArchive writes tasks with Horizon's archive writer.
func writeTaskArchive(t *testing.T, tasks ...*task.Task) string {
	t.Helper()
	path := t.TempDir() + "/tasks.zip"
	file, err := archive.Open(path, archive.ModeWrite)
	require.NoError(t, err)
	require.NoError(t, file.Task(tasks...))
	require.NoError(t, file.Close())
	return path
}

// writeRawTaskArchive writes a manifest and task files without manifest validation.
func writeRawTaskArchive(t *testing.T, manifest string, files map[string][]byte) string {
	t.Helper()
	path := t.TempDir() + "/tasks.zip"
	output, err := os.Create(path)
	require.NoError(t, err)
	writer := zip.NewWriter(output)

	manifestFile, err := writer.Create("manifest.json")
	require.NoError(t, err)
	_, err = manifestFile.Write([]byte(manifest))
	require.NoError(t, err)
	for name, contents := range files {
		file, err := writer.Create(name)
		require.NoError(t, err)
		_, err = file.Write(contents)
		require.NoError(t, err)
	}
	require.NoError(t, writer.Close())
	require.NoError(t, output.Close())
	return path
}

// mustJSON encodes a value and fails the test on error.
func mustJSON(t *testing.T, value any) []byte {
	t.Helper()
	data, err := json.Marshal(value)
	require.NoError(t, err)
	return data
}

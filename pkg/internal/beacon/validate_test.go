package beacon

import (
	"archive/zip"
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/store/models"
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
	tasks, err := LoadTaskArchive(path)
	require.NoError(t, err)
	require.Len(t, tasks, 1)
	require.Equal(t, "compass/example", tasks["compass/example"].Slug)
	require.Equal(t, string(models.ExecutionKindUsageOnly), tasks["compass/example"].Metadata[models.ExecutionKindMetadataKey])
	require.Equal(t, "preserved", tasks["compass/example"].Metadata["source"])

	valid, err := zipOK(path)
	require.NoError(t, err)
	require.True(t, valid)
}

// Verifies required execution fields are checked.
func TestLoadTaskArchiveRejectsInvalidTask(t *testing.T) {
	path := writeTaskArchive(t, &task.Task{Slug: "missing-model", Output: &schema.Output{}, Prompts: templates.Templates{&templates.Template{Role: prompts.RoleUser}}})

	tasks, err := LoadTaskArchive(path)
	require.Error(t, err)
	require.Nil(t, tasks)

	valid, err := zipOK(path)
	require.Error(t, err)
	require.False(t, valid)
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

	_, err = LoadTaskArchive(path)
	require.ErrorContains(t, err, "duplicate task route")
}

// Verifies missing task files are reported after iteration.
func TestLoadTaskArchiveReportsIteratorErrors(t *testing.T) {
	path := writeRawTaskArchive(t,
		`{"tasks":[{"slug":"first","path":"tasks/first.json"},{"slug":"missing","path":"tasks/missing.json"}]}`,
		map[string][]byte{"tasks/first.json": mustJSON(t, taskFixture("first"))},
	)

	_, err := LoadTaskArchive(path)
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
			models.ExecutionKindMetadataKey: string(models.ExecutionKindRelease),
			"source":                        "preserved",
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

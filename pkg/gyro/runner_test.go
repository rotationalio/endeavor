package gyro_test

import (
	"context"
	"database/sql"
	"io"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/blobs/mock"
	"go.rtnl.ai/endeavor/pkg/gyro"
	"go.rtnl.ai/endeavor/pkg/gyro/execution"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/horizon/attachments"
	"go.rtnl.ai/horizon/modality"
	"go.rtnl.ai/horizon/provider"
	"go.rtnl.ai/horizon/provider/auth"
	"go.rtnl.ai/horizon/task"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/mime"
)

func TestRunnerProcessAttachment(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, st.Close()) })

	blob := mock.New()
	blob.OnPut = func(ctx context.Context, src io.Reader) (uri string, err error) {
		return "mock://" + ulid.Make().String(), nil
	}

	releaseID := ulid.Make()
	release := &models.Release{
		Task:        &models.Task{},
		Environment: &models.Environment{},
	}
	release.ID = releaseID
	backend.OnRetrieveRelease = func(ulid.ULID) (*models.Release, error) { return release, nil }

	tsk := &task.Task{
		ID:    releaseID,
		Name:  "Human Readable Task",
		Model: task.Model{Slug: "mock/model"},
		Provider: &provider.Config{
			ID:           ulid.Make(),
			ProviderType: provider.ProviderTypeMock,
			APIType:      provider.APITypeMock,
			Credentials:  auth.NewNone(),
		},
	}

	t.Run("create media record", func(t *testing.T) {
		backend.OnCreateMedia = func(media *models.Media) (sql.Result, error) {
			return nil, nil
		}

		runner := gyro.NewRunnerWithStoreForTest(st, blob, gyro.MCPDependencies{})
		require.NoError(t, execution.Stamp(tsk, execution.Release))
		attachment := &attachments.Attachment{
			Filename:    "test.txt",
			ContentType: "text/plain",
			Data:        []byte("test"),
		}
		require.NoError(t, runner.Prepare(context.Background(), tsk))
		runner.ProcessAttachment(context.Background(), attachment)

		// Should add the input attachment to the generation.
		generation := gyro.RunnerGenerationForTest(runner)
		require.Equal(t, 1, len(generation.InputAttachments))
		att := generation.InputAttachments[0]
		require.Equal(t, attachment.ID, att.ID)
		require.Equal(t, attachment.Filename, att.Name)
		require.Equal(t, mime.TextPlain, att.ContentType)
		require.Equal(t, modality.Text, att.Modality)
		require.NotEmpty(t, att.URI)
		require.NotEmpty(t, att.Checksum)
	})

	t.Run("media already exists", func(t *testing.T) {
		backend.OnRetrieveMedia = func(id ulid.ULID) (*models.Media, error) {
			return &models.Media{
				BaseModel:   tidal.BaseModel{ID: ulid.Make()},
				ContentType: mime.TextPlain,
				Modality:    modality.Text,
			}, nil
		}

		runner := gyro.NewRunnerWithStoreForTest(st, blob, gyro.MCPDependencies{})
		require.NoError(t, execution.Stamp(tsk, execution.Release))
		attachment := &attachments.Attachment{
			ID: ulid.Make(),
		}
		require.NoError(t, runner.Prepare(context.Background(), tsk))
		runner.ProcessAttachment(context.Background(), attachment)

		// Should add the input attachment to the generation.
		generation := gyro.RunnerGenerationForTest(runner)
		require.Equal(t, 1, len(generation.InputAttachments))
		att := generation.InputAttachments[0]
		require.NotEmpty(t, att.ID)
		require.Equal(t, mime.TextPlain, att.ContentType)
		require.Equal(t, modality.Text, att.Modality)
	})
}

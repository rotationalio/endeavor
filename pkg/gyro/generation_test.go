package gyro

import (
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"testing"

	"github.com/stretchr/testify/require"
	blobsmock "go.rtnl.ai/endeavor/pkg/blobs/mock"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	storemock "go.rtnl.ai/endeavor/pkg/store/mock"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/horizon/attachments"
	"go.rtnl.ai/horizon/modality"
	"go.rtnl.ai/horizon/task"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/mime"
)

//=======================
// OutputText
//=======================

// Ensures outputText correctly converts various input types to sql.NullString.
func TestOutputText(t *testing.T) {
	tests := []struct {
		name   string
		input  any
		expect sql.NullString
	}{
		{
			name:   "nil",
			input:  nil,
			expect: sql.NullString{},
		},
		{
			name:  "string",
			input: "plain text",
			expect: sql.NullString{
				String: "plain text",
				Valid:  true,
			},
		},
		{
			name:  "raw JSON",
			input: json.RawMessage(`{"domain":"Healthcare"}`),
			expect: sql.NullString{
				String: `{"domain":"Healthcare"}`,
				Valid:  true,
			},
		},
		{
			name:  "bytes",
			input: []byte(`{"domain":"Healthcare"}`),
			expect: sql.NullString{
				String: `{"domain":"Healthcare"}`,
				Valid:  true,
			},
		},
		{
			name:  "structured value",
			input: map[string]string{"domain": "Healthcare"},
			expect: sql.NullString{
				String: `{"domain":"Healthcare"}`,
				Valid:  true,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			actual, err := outputText(test.input)
			require.NoError(t, err)
			require.Equal(t, test.expect, actual)
		})
	}
}

// TestPersistGenerationWhenUsageFails verifies that generation persistence and
// usage recording use separate transactions.
func TestPersistGenerationWhenUsageFails(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)

	executionErr := errors.New("inference failed after partial output")
	expectedErr := errors.New("usage recording failed")
	var persisted *models.Generation
	persistedGenerations := make(map[ulid.ULID]*models.Generation)
	backend.OnCreateGeneration = func(generation *models.Generation) (sql.Result, error) {
		persisted = generation
		persistedGenerations[generation.ID] = generation
		return nil, nil
	}
	backend.OnRetrieveGeneration = func(id ulid.ULID) (*models.Generation, error) {
		return persistedGenerations[id], nil
	}
	backend.OnRecordUsage = func(*models.Generation, string, string) error {
		return expectedErr
	}

	g := &Gyro{db: st}
	generation := &models.Generation{ExperimentID: ulid.NullULID{ULID: ulid.Make(), Valid: true}}
	saved, err := g.persistGeneration(context.Background(), generation, &task.Output{
		Output: "output",
		Model:  task.Model{Slug: "model"},
	}, executionErr, ulid.Make(), ulid.Make())
	require.ErrorIs(t, err, executionErr)
	require.ErrorIs(t, err, expectedErr)
	require.NotNil(t, persisted)
	require.Same(t, persisted, saved)
	require.Equal(t, executionErr.Error(), persisted.Error.String)
	require.Equal(t, "output", persisted.OutputText.String)
	require.JSONEq(t, `{"slug":"model"}`, string(persisted.Model.JSONB))
	retrieved, err := st.RetrieveGeneration(context.Background(), persisted.ID)
	require.NoError(t, err)
	require.Same(t, persisted, retrieved)
	backend.AssertCalls(t, storemock.CreateGeneration, 1)
	backend.AssertCalls(t, storemock.RecordUsage, 1)
}

// Test that media attachments are persisted along with the generation.
func TestGenerationWithAttachments(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)

	var createdMedia []*models.Media
	backend.OnCreateGeneration = func(generation *models.Generation) (sql.Result, error) {
		return nil, nil
	}
	backend.OnCreateMedia = func(media *models.Media) (sql.Result, error) {
		createdMedia = append(createdMedia, media)
		return nil, nil
	}

	var createdGenerationMedia []*models.GenerationMedia
	backend.OnCreateGenerationMedia = func(row *models.GenerationMedia) (sql.Result, error) {
		createdGenerationMedia = append(createdGenerationMedia, row)
		return nil, nil
	}
	backend.OnRecordUsage = func(*models.Generation, string, string) error {
		return nil
	}

	blobs := blobsmock.New()
	blobs.OnPut = func(ctx context.Context, src io.Reader) (uri string, err error) {
		return "imageURL", nil
	}

	g := &Gyro{db: st, blobs: blobs}
	generation := &models.Generation{ExperimentID: ulid.NullULID{ULID: ulid.Make(), Valid: true}}
	saved, err := g.persistGeneration(context.Background(), generation, &task.Output{
		Output: "output",
		Model:  task.Model{Slug: "model"},
		Attachments: attachments.Attachments{
			{
				ID:          ulid.Make(),
				Filename:    "image.png",
				ContentType: "image/png",
				URL:         "https://example.com/image.png",
				Data:        []byte{0x00, 0x01, 0x02, 0x03},
			},
			{
				ID:          ulid.Make(),
				Filename:    "image.jpeg",
				ContentType: "image/jpeg",
				URL:         "https://example.com/image.jpg",
				Data:        []byte{0x04, 0x05, 0x06, 0x07},
			},
		},
	}, nil, ulid.Make(), ulid.Make())
	require.NoError(t, err)
	require.NotNil(t, saved)

	// Verify the media objects were created.
	require.Len(t, createdMedia, 2)
	require.Equal(t, "image.png", createdMedia[0].Name)
	require.Equal(t, mime.ImagePNG, createdMedia[0].ContentType)
	require.Equal(t, "imageURL", createdMedia[0].URI)
	require.Equal(t, modality.Image, createdMedia[0].Modality)
	require.Greater(t, createdMedia[0].FileSize, int64(0))
	require.NotEmpty(t, createdMedia[0].Checksum)
	require.Equal(t, "model", createdMedia[0].GeneratedBy.String)

	require.Equal(t, "image.jpeg", createdMedia[1].Name)
	require.Equal(t, mime.ImageJPEG, createdMedia[1].ContentType)
	require.Equal(t, "imageURL", createdMedia[1].URI)
	require.Equal(t, modality.Image, createdMedia[1].Modality)
	require.Greater(t, createdMedia[1].FileSize, int64(0))
	require.NotEmpty(t, createdMedia[1].Checksum)
	require.Equal(t, "model", createdMedia[1].GeneratedBy.String)

	require.Len(t, createdGenerationMedia, 2)
	require.Equal(t, saved.ID, createdGenerationMedia[0].GenerationID)
	require.Equal(t, createdMedia[0].ID, createdGenerationMedia[0].MediaID)
	require.True(t, createdGenerationMedia[0].IsOutput)
	require.Equal(t, saved.Created, createdGenerationMedia[0].Created)
	require.Equal(t, saved.ID, createdGenerationMedia[1].GenerationID)
	require.Equal(t, createdMedia[1].ID, createdGenerationMedia[1].MediaID)
	require.True(t, createdGenerationMedia[1].IsOutput)
	require.Equal(t, saved.Created, createdGenerationMedia[1].Created)
}

// Input media is reused across generations; persistence only creates new
// generation-media links and never copies the source media or its blob.
func TestGenerationInputMediaIsLinkedWithoutRecreatingMedia(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)

	// The mock backend does not assign database IDs, so assign a distinct ID to
	// each persisted generation for the association assertions below.
	backend.OnCreateGeneration = func(generation *models.Generation) (sql.Result, error) {
		generation.ID = ulid.Make()
		return nil, nil
	}

	// Track any media-row writes separately from the generation-media links.
	// Input persistence should hit only the latter.
	var links []*models.GenerationMedia
	backend.OnCreateGenerationMedia = func(link *models.GenerationMedia) (sql.Result, error) {
		links = append(links, link)
		return nil, nil
	}
	backend.OnRecordUsage = func(*models.Generation, string, string) error {
		return nil
	}
	backend.OnCreateMedia = func(media *models.Media) (sql.Result, error) {
		// should not be called
		return nil, nil
	}

	// Both generations represent attempts using the same persisted test-case
	// input media; the second models a retry/new execution.
	inputMedia := &models.Media{}
	inputMedia.ID = ulid.Make()
	g := &Gyro{db: st}
	generations := []*models.Generation{
		{ExperimentID: ulid.NullULID{ULID: ulid.Make(), Valid: true}, InputAttachments: []*models.Media{inputMedia}},
		{ExperimentID: ulid.NullULID{ULID: ulid.Make(), Valid: true}, InputAttachments: []*models.Media{inputMedia}},
	}

	for _, generation := range generations {
		saved, err := g.persistGeneration(context.Background(), generation, &task.Output{}, nil, ulid.Zero, ulid.Zero)
		require.NoError(t, err)
		require.Same(t, generation, saved)
	}

	// Neither attempt created the input media record; each got its own link
	// to the original media ID, marked as input rather than output.
	backend.AssertNotCalled(t, storemock.CreateMedia)
	require.Len(t, links, 2, "not all input media links were created")
	for i, link := range links {
		require.Equal(t, generations[i].ID, link.GenerationID)
		require.Equal(t, inputMedia.ID, link.MediaID)
		require.False(t, link.IsOutput)
	}
	require.NotEqual(t, links[0].GenerationID, links[1].GenerationID)
}

package gyro

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/coffer/credentials"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/mock"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/horizon/modality"
	"go.rtnl.ai/horizon/prompts"
	"go.rtnl.ai/horizon/prompts/templates"
	"go.rtnl.ai/horizon/provider"
	"go.rtnl.ai/horizon/provider/auth"
	"go.rtnl.ai/horizon/render"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/conn"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

type mockPurser struct{}

func (m *mockPurser) Store(ctx context.Context, namespace string, data []byte) (string, error) {
	return "", nil
}

func (m *mockPurser) Retrieve(ctx context.Context, namespace string, id string) ([]byte, error) {
	return json.RawMessage(`{"type": "api_key", "api_key": "secret"}`), nil
}

func (m *mockPurser) Update(ctx context.Context, namespace string, id string, data []byte) error {
	return nil
}

func (m *mockPurser) Delete(ctx context.Context, namespace string, id string) error {
	return nil
}

func TestExperimentPreflight(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)

	credentials.SetTransactionPurser(func(tx conn.Tx) (credentials.SecretPurser, error) {
		return &mockPurser{}, nil
	})

	model := &models.Model{
		Name:       "Model",
		Slug:       "model",
		ProviderID: ulid.NullULID{Valid: true, ULID: ulid.Make()},
	}

	preflight := func(ctx context.Context, experiment *models.Experiment) error {
		return st.WithReadOnly(ctx, func(tx *store.Txn) error {
			return ExperimentPreflight(ctx, tx, experiment)
		})
	}

	t.Run("missing model", func(t *testing.T) {
		err := preflight(context.Background(), &models.Experiment{})
		require.ErrorIs(t, err, errors.ErrMissingModel)
	})

	t.Run("model restricted", func(t *testing.T) {
		backend.OnRetrieveModel = func(id sql.NamedArg) (*models.Model, error) {
			return &models.Model{
				Restricted: true,
			}, nil
		}

		err := preflight(context.Background(), &models.Experiment{ModelID: ulid.NullULID{Valid: true, ULID: ulid.Make()}})
		require.ErrorIs(t, err, errors.ErrModelRestricted)
	})

	t.Run("invalid model", func(t *testing.T) {
		backend.OnRetrieveModel = func(id sql.NamedArg) (*models.Model, error) {
			return model, nil
		}

		err := preflight(context.Background(), &models.Experiment{InputModality: modality.Image, ModelID: ulid.NullULID{Valid: true, ULID: ulid.Make()}})
		require.Error(t, err)
		require.ErrorContains(t, err, "does not support Image input")
	})

	t.Run("missing provider", func(t *testing.T) {
		backend.OnRetrieveProvider = func(id sql.NamedArg) (*models.Provider, error) {
			return nil, errors.ErrNotFound
		}

		err := preflight(context.Background(), &models.Experiment{ModelID: ulid.NullULID{Valid: true, ULID: ulid.Make()}})
		require.ErrorIs(t, err, errors.ErrNotFound)
	})

	t.Run("invalid provider", func(t *testing.T) {
		backend.OnRetrieveProvider = func(id sql.NamedArg) (*models.Provider, error) {
			return &models.Provider{
				BaseModel:    tidal.BaseModel{ID: ulid.Make()},
				ProviderType: provider.ProviderTypeOpenAI,
				Endpoint:     "http://example.com",
				CatalogURL:   "http://example.com/models",
				APIType:      provider.APITypeOpenAIChatCompletions,
			}, nil
		}
		backend.OnRetrieveDefaultProviderCredential = func(providerID ulid.ULID) (*models.ProviderCredential, error) {
			return &models.ProviderCredential{
				AuthType: auth.TypeAPIKey,
			}, nil
		}
		model.OutputModality = modality.NullModality{Valid: true, Modality: modality.Image}

		err := preflight(context.Background(), &models.Experiment{OutputModality: modality.Image, ModelID: ulid.NullULID{Valid: true, ULID: ulid.Make()}})
		require.Error(t, err)
		require.ErrorContains(t, err, "output modality Image is not supported by the provider")
	})

	t.Run("missing test cases", func(t *testing.T) {
		backend.OnListExperimentTestCases = func(filter filter.ListFilter) (tidal.Cursor[*models.ExperimentTestCase], error) {
			return mock.SliceCursor([]*models.ExperimentTestCase{}), nil
		}

		err := preflight(context.Background(), &models.Experiment{ModelID: ulid.NullULID{Valid: true, ULID: ulid.Make()}})
		require.ErrorIs(t, err, errors.ErrNoTestCases)
	})

	t.Run("invalid render", func(t *testing.T) {
		backend.OnListExperimentTestCases = func(filter filter.ListFilter) (tidal.Cursor[*models.ExperimentTestCase], error) {
			return mock.SliceCursor([]*models.ExperimentTestCase{
				{
					TestCaseVersionID: ulid.Make(),
				},
			}), nil
		}
		backend.OnRetrieveTestCaseVersion = func(id ulid.ULID) (*models.TestCaseVersion, error) {
			return &models.TestCaseVersion{
				Context: fields.NullJSONB{Valid: true, JSONB: fields.JSONB(json.RawMessage(`{"context": "value"}`))},
			}, nil
		}

		experiment := &models.Experiment{ModelID: ulid.NullULID{Valid: true, ULID: ulid.Make()}}
		prompts := templates.Templates{
			{
				Index:    0,
				Role:     prompts.RoleUser,
				Content:  "{{ . ",
				Renderer: render.Go,
			},
		}
		data, err := json.Marshal(prompts)
		require.NoError(t, err)
		experiment.Prompts = fields.NullJSONB{Valid: true, JSONB: fields.JSONB(data)}
		err = preflight(context.Background(), experiment)
		require.Error(t, err)
		require.ErrorIs(t, err, errors.ErrPromptRender)
		require.ErrorContains(t, err, "Unclosed action")
	})

	t.Run("preflight good", func(t *testing.T) {
		backend.OnListExperimentTestCases = func(filter filter.ListFilter) (tidal.Cursor[*models.ExperimentTestCase], error) {
			return mock.SliceCursor([]*models.ExperimentTestCase{
				{
					TestCaseVersionID: ulid.Make(),
				},
			}), nil
		}

		experiment := &models.Experiment{ModelID: ulid.NullULID{Valid: true, ULID: ulid.Make()}}
		prompts := templates.Templates{
			{
				Index:    0,
				Role:     prompts.RoleUser,
				Content:  "{{ . }}",
				Renderer: render.Go,
			},
		}
		data, err := json.Marshal(prompts)
		require.NoError(t, err)
		experiment.Prompts = fields.NullJSONB{Valid: true, JSONB: fields.JSONB(data)}
		err = preflight(context.Background(), experiment)
		require.NoError(t, err)
	})
}

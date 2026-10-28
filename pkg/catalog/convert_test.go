package catalog_test

import (
	"database/sql"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/catalog"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/horizon/modality"
	"go.rtnl.ai/horizon/provider"
	"go.rtnl.ai/horizon/provider/auth"
	hc "go.rtnl.ai/horizon/provider/catalog"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

// TestFromCatalog_mapsAllFields verifies catalog model fields map onto store models.
func TestFromCatalog_mapsAllFields(t *testing.T) {
	t.Parallel()

	ctxSize := int32(8192)
	inputCost := 0.01
	outputCost := 0.02
	tpm := int32(1000)
	rpm := int32(60)
	moderated := true
	licenseID := ulid.Make()
	published := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	p := &models.Provider{APIType: provider.APITypeOpenAIChatCompletions}
	p.ID = ulid.Make()

	src := hc.Model{
		Name:           "GPT Test",
		Slug:           "gpt-test",
		Description:    "desc",
		Author:         "openai",
		Published:      published,
		License:        "MIT License",
		InputModality:  modality.Text,
		OutputModality: modality.Text,
		Size:           "large",
		ContextSize:    &ctxSize,
		InputCost:      &inputCost,
		OutputCost:     &outputCost,
		TPMLimit:       &tpm,
		RPMLimit:       &rpm,
		IsModerated:    &moderated,
		Links:          hc.Links{{Tag: "docs", Display: "Docs", URL: "https://example.com"}},
		Architecture:   hc.Architecture{{Tag: "family", Display: "Family", Value: "gpt"}},
		Parameters:     []hc.Parameter{{Tag: "temperature", Display: "Temperature"}},
		Pricing:        hc.Pricing{{Tag: "input", Display: "Input", Amount: "0.01"}},
		Limits:         hc.Limits{{Tag: "context", Display: "Context", Maximum: 8192}},
		EnergyUsage:    json.RawMessage(`{"kwh":1.2}`),
		Endpoint:       "https://api.example.com",
		AuthType:       auth.TypeAPIKey,
	}
	policies := []*models.ModelGovernancePolicy{
		{Name: "context size", PolicyType: enum.PolicyTypeModel, Constraints: json.RawMessage(`{"context_size":{"max":4096}}`)},
		{Name: "commercial", PolicyType: enum.PolicyTypeLicense, Constraints: json.RawMessage(`{"license":"commercial"}`)},
	}

	out, err := catalog.FromCatalogWithLicenseForTest(src, p, "MIT License", licenseID, policies)

	require.NoError(t, err)
	require.Equal(t, p.ID, out.ProviderID.ULID)
	require.Equal(t, "GPT Test", out.Name)
	require.Equal(t, "gpt-test", out.Slug)
	require.Equal(t, "desc", out.Description.String)
	require.True(t, out.Description.Valid)
	require.Equal(t, "openai", out.Author.String)
	require.Equal(t, published, out.Published.Time())
	require.Equal(t, licenseID, out.LicenseID.ULID)
	require.True(t, out.LicenseID.Valid)
	require.Equal(t, modality.Text, out.InputModality.Modality)
	require.Equal(t, modality.Text, out.OutputModality.Modality)
	require.Equal(t, "large", out.Size.String)
	require.Equal(t, ctxSize, out.ContextSize.Int32)
	require.Equal(t, inputCost, out.InputCost.Float64)
	require.Equal(t, outputCost, out.OutputCost.Float64)
	require.Equal(t, tpm, out.TPMLimit.Int32)
	require.Equal(t, rpm, out.RPMLimit.Int32)
	require.True(t, out.IsModerated.Bool)
	require.True(t, out.Links.Valid)
	require.True(t, out.Architecture.Valid)
	require.True(t, out.Parameters.Valid)
	require.True(t, out.Pricing.Valid)
	require.True(t, out.Limits.Valid)
	require.True(t, out.EnergyUsage.Valid)
	require.Equal(t, provider.APITypeOpenAIChatCompletions, out.APIType)
	require.Equal(t, "https://api.example.com", out.Endpoint.String)
	require.Equal(t, auth.TypeAPIKey, out.AuthType)
	require.True(t, out.Restricted)
}

// TestFromCatalog_slugFromName verifies slug generation when the catalog omits slug.
func TestFromCatalog_slugFromName(t *testing.T) {
	t.Parallel()

	p := &models.Provider{APIType: provider.APITypeOpenAIChatCompletions}
	p.ID = ulid.Make()

	out, err := catalog.FromCatalogForTest(hc.Model{Name: "My Model"}, p, nil)
	require.NoError(t, err)
	require.Equal(t, "my-model", out.Slug)
}

// TestMergeFromCatalog_preservesStoreOwnedFields verifies catalog updates leave
// slug, usage, and credentials untouched.
func TestMergeFromCatalog_preservesStoreOwnedFields(t *testing.T) {
	t.Parallel()

	usageID := ulid.Make()
	credID := ulid.Make()
	existing := &models.Model{
		Name:        "old",
		Slug:        "keep-slug",
		UsageID:     ulid.NullULID{ULID: usageID, Valid: true},
		Credentials: ulid.NullULID{ULID: credID, Valid: true},
	}
	p := &models.Provider{APIType: provider.APITypeOpenAIResponses}

	catalog.MergeFromCatalogForTest(existing, hc.Model{
		Name:     "new-name",
		AuthType: auth.TypeAPIKey,
	}, p, nil)

	require.Equal(t, "new-name", existing.Name)
	require.Equal(t, "keep-slug", existing.Slug)
	require.Equal(t, usageID, existing.UsageID.ULID)
	require.Equal(t, credID, existing.Credentials.ULID)
	require.Equal(t, auth.TypeAPIKey, existing.AuthType)
}

// TestMergeFromCatalog_clearsOptionalFields verifies empty catalog values clear store fields.
func TestMergeFromCatalog_clearsOptionalFields(t *testing.T) {
	t.Parallel()

	ctxSize := int32(100)
	inputCost := 1.0
	existing := &models.Model{
		Name:        "model",
		Slug:        "model",
		Description: sqlNullString("old"),
		ContextSize: sqlNullInt32(ctxSize),
		InputCost:   sqlNullFloat64(inputCost),
		Restricted:  true,
	}
	provider := &models.Provider{APIType: provider.APITypeOpenAIChatCompletions}
	policies := []*models.ModelGovernancePolicy{
		{Name: "context size", PolicyType: enum.PolicyTypeModel, Constraints: json.RawMessage(`{"context_size":{"min":64}}`)},
	}

	catalog.MergeFromCatalogForTest(existing, hc.Model{
		Name: "model",
		Slug: "model",
	}, provider, policies)

	require.False(t, existing.Description.Valid)
	require.False(t, existing.ContextSize.Valid)
	require.False(t, existing.InputCost.Valid)
	require.True(t, existing.Restricted)
}

// TestMergeFromCatalog_clearsModalitiesAndAuth verifies zero catalog modalities and
// unknown auth clear previously stored values.
func TestMergeFromCatalog_clearsModalitiesAndAuth(t *testing.T) {
	t.Parallel()

	existing := &models.Model{
		Name:           "model",
		Slug:           "model",
		InputModality:  modality.Text.NullModality(),
		OutputModality: modality.Image.NullModality(),
		AuthType:       auth.TypeAPIKey,
	}
	provider := &models.Provider{APIType: provider.APITypeOpenAIChatCompletions}

	catalog.MergeFromCatalogForTest(existing, hc.Model{
		Name: "model",
		Slug: "model",
	}, provider, nil)

	require.False(t, existing.InputModality.Valid)
	require.False(t, existing.OutputModality.Valid)
	require.Equal(t, auth.TypeUnknown, existing.AuthType)
}

// TestMetadataEqual_detectsFieldChanges verifies MetadataEqual for each synced field.
func TestMetadataEqual_detectsFieldChanges(t *testing.T) {
	t.Parallel()

	base := func() *models.Model {
		ctxSize := int32(100)
		inputCost := 0.5
		return &models.Model{
			Name:           "name",
			Slug:           "slug",
			Description:    sqlNullString("desc"),
			Author:         sqlNullString("author"),
			Published:      fields.Time(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)),
			LicenseID:      ulid.NullULID{ULID: ulid.Make(), Valid: true},
			InputModality:  modality.Text.NullModality(),
			OutputModality: modality.Text.NullModality(),
			Size:           sqlNullString("size"),
			ContextSize:    sqlNullInt32(ctxSize),
			InputCost:      sqlNullFloat64(inputCost),
			Restricted:     false,
			APIType:        provider.APITypeOpenAIChatCompletions,
			AuthType:       auth.TypeAPIKey,
		}
	}

	tests := []struct {
		name   string
		mutate func(*models.Model)
	}{
		{name: "name", mutate: func(m *models.Model) { m.Name = "other" }},
		{name: "slug", mutate: func(m *models.Model) { m.Slug = "other" }},
		{name: "description", mutate: func(m *models.Model) { m.Description = sqlNullString("other") }},
		{name: "author", mutate: func(m *models.Model) { m.Author = sqlNullString("other") }},
		{name: "restricted", mutate: func(m *models.Model) { m.Restricted = true }},
		{name: "api_type", mutate: func(m *models.Model) { m.APIType = provider.APITypeOpenAIResponses }},
		{name: "auth_type", mutate: func(m *models.Model) { m.AuthType = auth.TypeOAuth2Client }},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			left := base()
			right := base()
			tc.mutate(right)
			require.False(t, left.MetadataEqual(right))
		})
	}
}

func sqlNullString(s string) sql.NullString {
	return sql.NullString{String: s, Valid: true}
}

func sqlNullInt32(v int32) sql.NullInt32 {
	return sql.NullInt32{Int32: v, Valid: true}
}

func sqlNullFloat64(v float64) sql.NullFloat64 {
	return sql.NullFloat64{Float64: v, Valid: true}
}

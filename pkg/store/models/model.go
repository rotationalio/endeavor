package models

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/governance"
	"go.rtnl.ai/endeavor/pkg/slugify"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/horizon/modality"
	"go.rtnl.ai/horizon/provider"
	"go.rtnl.ai/horizon/provider/auth"
	"go.rtnl.ai/horizon/provider/catalog"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

// Models are the specific instances of LLMs, VLMs, and other AI services that providers
// offer. Models are used by tasks to perform inferences and AI generations.
//
// NOTE: the model slug is also used to identify the model to the AI provider so it
// cannot be edited or made unique in the endeavor database. This might cause a conflict
// if two different providers use the same model slug. The slug should be unique with
// respect to the provider.
type Model struct {
	tidal.BaseModel
	ProviderID     ulid.NullULID               // The ID of the provider that hosts this model
	ProviderName   sql.NullString              // The name of the provider that hosts this model (NOTE: even though provider.Name is NOT NULL, this is a LEFT JOIN and provider ID can be null, which would make name NULL)
	Name           string                      // Name of the model
	Slug           string                      // Slug that uniquely identifies the model within the provider (usually unique for provider but cannot be used for URLs)
	Description    sql.NullString              // Brief description of the model
	Links          fields.NullJSONB            // Related links for the model
	Author         sql.NullString              // The author or organization that created the model
	Published      fields.Timestamp            // The date the model was published (zero = unpublished)
	LicenseID      ulid.NullULID               // The ID of the license that governs use of this model
	InputModality  modality.NullModality       // The input modalities supported by the model
	OutputModality modality.NullModality       // The output modalities supported by the model
	Architecture   fields.NullJSONB            // Model architecture metadata
	Size           sql.NullString              // Human-readable model size
	ContextSize    sql.NullInt32               // Maximum context size in tokens
	Parameters     fields.NullJSONB            // Model parameters and configuration
	Capabilities   catalog.NullModelCapability // The capabilities supported by the model (e.g. tools)
	Pricing        fields.NullJSONB            // Provider pricing metadata
	InputCost      sql.NullFloat64             // Estimated USD cost per input token
	OutputCost     sql.NullFloat64             // Estimated USD cost per output token
	TPMLimit       sql.NullInt32               // Tokens per minute rate limit
	RPMLimit       sql.NullInt32               // Requests per minute rate limit
	Limits         fields.NullJSONB            // Additional rate or usage limits
	IsModerated    sql.NullBool                // Whether the provider moderates model outputs
	EnergyUsage    fields.NullJSONB            // Energy usage metadata for the model
	APIType        provider.APIType            // Model-specific API; unknown inherits Provider.APIType
	Endpoint       sql.NullString              // Override endpoint URL for the model
	AuthType       auth.Type                   // The authentication method used to access the model
	Credentials    ulid.NullULID               // The ID of the credentials used to access the model
	UsageID        ulid.NullULID               // The ID of the cached usage aggregate for this model
	Restricted     bool                        // Whether the model is restricted by a governance policy

	// Associations
	Provider     *Provider                // The provider that hosts this model
	License      *License                 // The license that governs use of this model
	RestrictedBy []*ModelGovernancePolicy // The governance policies that restrict this model
	Usage        *Usage                   // The usage information for the model
}

var (
	_ tidal.Model        = (*Model)(nil)
	_ tidal.Preparer     = (*Model)(nil)
	_ tidal.Validator    = (*Model)(nil)
	_ governance.Subject = (*Model)(nil)
)

//===========================================================================
// Model Model Methods
//===========================================================================

// NOTE: because provider_name is a joined column, it cannot be included in the model
// fields list, but it is included in the scan since the crud package has the list and
// retrieve methods modified to include that column.
var modelFields = [32]string{
	"id",
	"provider_id",
	"name",
	"slug",
	"description",
	"links",
	"author",
	"published",
	"license_id",
	"input_modality",
	"output_modality",
	"architecture",
	"size",
	"context_size",
	"parameters",
	"capabilities",
	"pricing",
	"input_cost",
	"output_cost",
	"tpm_limit",
	"rpm_limit",
	"limits",
	"is_moderated",
	"energy_usage",
	"api_type",
	"endpoint",
	"auth_type",
	"credentials",
	"usage_id",
	"restricted",
	"created",
	"modified",
}

// Scan reads a model row from the database.
func (m *Model) Scan(op tidal.Operation, scanner tidal.Scanner) error {
	switch op {
	case tidal.List, tidal.Retrieve:
		return scanner.Scan(
			&m.ID,
			&m.ProviderID,
			&m.Name,
			&m.Slug,
			&m.Description,
			&m.Links,
			&m.Author,
			&m.Published,
			&m.LicenseID,
			&m.InputModality,
			&m.OutputModality,
			&m.Architecture,
			&m.Size,
			&m.ContextSize,
			&m.Parameters,
			&m.Capabilities,
			&m.Pricing,
			&m.InputCost,
			&m.OutputCost,
			&m.TPMLimit,
			&m.RPMLimit,
			&m.Limits,
			&m.IsModerated,
			&m.EnergyUsage,
			&m.APIType,
			&m.Endpoint,
			&m.AuthType,
			&m.Credentials,
			&m.UsageID,
			&m.Restricted,
			&m.Created,
			&m.Modified,

			// NOTE: provider_name is joined from the providers table, the JOIN is modified
			// in the crud package to include that column.
			&m.ProviderName,
		)
	default:
		return scanner.Scan(
			&m.ID,
			&m.ProviderID,
			&m.Name,
			&m.Slug,
			&m.Description,
			&m.Links,
			&m.Author,
			&m.Published,
			&m.LicenseID,
			&m.InputModality,
			&m.OutputModality,
			&m.Architecture,
			&m.Size,
			&m.ContextSize,
			&m.Parameters,
			&m.Capabilities,
			&m.Pricing,
			&m.InputCost,
			&m.OutputCost,
			&m.TPMLimit,
			&m.RPMLimit,
			&m.Limits,
			&m.IsModerated,
			&m.EnergyUsage,
			&m.APIType,
			&m.Endpoint,
			&m.AuthType,
			&m.Credentials,
			&m.UsageID,
			&m.Restricted,
			&m.Created,
			&m.Modified,
		)
	}
}

// Fields returns the model columns for the given operation.
func (m *Model) Fields(_ tidal.Operation) []string {
	return modelFields[:]
}

// Params returns named arguments for insert and update operations.
func (m *Model) Params(op tidal.Operation) []sql.NamedArg {
	switch op {
	case tidal.Update:
		return []sql.NamedArg{
			{Name: "id", Value: m.ID},
			{Name: "name", Value: m.Name},
			{Name: "slug", Value: m.Slug},
			{Name: "description", Value: m.Description},
			{Name: "links", Value: m.Links},
			{Name: "author", Value: m.Author},
			{Name: "published", Value: m.Published},
			{Name: "license_id", Value: m.LicenseID},
			{Name: "input_modality", Value: m.InputModality},
			{Name: "output_modality", Value: m.OutputModality},
			{Name: "architecture", Value: m.Architecture},
			{Name: "size", Value: m.Size},
			{Name: "context_size", Value: m.ContextSize},
			{Name: "parameters", Value: m.Parameters},
			{Name: "capabilities", Value: m.Capabilities},
			{Name: "pricing", Value: m.Pricing},
			{Name: "input_cost", Value: m.InputCost},
			{Name: "output_cost", Value: m.OutputCost},
			{Name: "tpm_limit", Value: m.TPMLimit},
			{Name: "rpm_limit", Value: m.RPMLimit},
			{Name: "limits", Value: m.Limits},
			{Name: "is_moderated", Value: m.IsModerated},
			{Name: "energy_usage", Value: m.EnergyUsage},
			{Name: "api_type", Value: m.APIType},
			{Name: "endpoint", Value: m.Endpoint},
			{Name: "auth_type", Value: m.AuthType},
			{Name: "credentials", Value: m.Credentials},
			{Name: "restricted", Value: m.Restricted},
			{Name: "modified", Value: m.Modified},
		}
	default:
		return []sql.NamedArg{
			{Name: "id", Value: m.ID},
			{Name: "provider_id", Value: m.ProviderID},
			{Name: "name", Value: m.Name},
			{Name: "slug", Value: m.Slug},
			{Name: "description", Value: m.Description},
			{Name: "links", Value: m.Links},
			{Name: "author", Value: m.Author},
			{Name: "published", Value: m.Published},
			{Name: "license_id", Value: m.LicenseID},
			{Name: "input_modality", Value: m.InputModality},
			{Name: "output_modality", Value: m.OutputModality},
			{Name: "architecture", Value: m.Architecture},
			{Name: "size", Value: m.Size},
			{Name: "context_size", Value: m.ContextSize},
			{Name: "parameters", Value: m.Parameters},
			{Name: "capabilities", Value: m.Capabilities},
			{Name: "pricing", Value: m.Pricing},
			{Name: "input_cost", Value: m.InputCost},
			{Name: "output_cost", Value: m.OutputCost},
			{Name: "tpm_limit", Value: m.TPMLimit},
			{Name: "rpm_limit", Value: m.RPMLimit},
			{Name: "limits", Value: m.Limits},
			{Name: "is_moderated", Value: m.IsModerated},
			{Name: "energy_usage", Value: m.EnergyUsage},
			{Name: "api_type", Value: m.APIType},
			{Name: "endpoint", Value: m.Endpoint},
			{Name: "auth_type", Value: m.AuthType},
			{Name: "credentials", Value: m.Credentials},
			{Name: "usage_id", Value: m.UsageID},
			{Name: "restricted", Value: m.Restricted},
			{Name: "created", Value: m.Created},
			{Name: "modified", Value: m.Modified},
		}
	}
}

// Prepare sets base timestamps and slug defaults before persistence.
func (m *Model) Prepare(op tidal.Operation) {
	m.BaseModel.Prepare(op)

	if m.Slug == "" && m.Name != "" {
		m.Slug = slugify.Slugify(m.Name)
	}
}

// Validate checks required fields and VARCHAR limits before persistence.
func (m *Model) Validate(op tidal.Operation) (err error) {
	if err = m.BaseModel.Validate(op); err != nil {
		return err
	}

	return joinValidation(err,
		requireSlugWhenName(m.Name, m.Slug),
		requireNonEmpty(m.Name),
		requireNonEmpty(m.Slug),
		requireMaxLength(m.Name, maxVarchar256),
		requireMaxLength(m.Slug, maxVarchar256),
		requireNullStringMaxLength(m.Author, maxVarchar512),
		requireNullStringMaxLength(m.Size, maxVarchar64),
		requireNullStringMaxLength(m.Endpoint, maxVarchar2000),
		requireNullFloat64Finite(m.InputCost),
		requireNullFloat64Finite(m.OutputCost),
	)
}

// Compare provides a stable total ordering over all persisted Model fields.
func (m *Model) Compare(other *Model) int {
	if m == nil || other == nil {
		if m == other {
			return 0
		}
		if m == nil {
			return -1
		}
		return 1
	}
	if c := m.BaseModel.Compare(other.BaseModel); c != 0 {
		return c
	}
	if c := CompareNullULID(m.ProviderID, other.ProviderID); c != 0 {
		return c
	}
	if c := CompareNullString(m.ProviderName, other.ProviderName); c != 0 {
		return c
	}
	if c := strings.Compare(m.Name, other.Name); c != 0 {
		return c
	}
	if c := strings.Compare(m.Slug, other.Slug); c != 0 {
		return c
	}
	if c := CompareNullString(m.Description, other.Description); c != 0 {
		return c
	}
	if c := CompareNullJSONB(m.Links, other.Links); c != 0 {
		return c
	}
	if c := CompareNullString(m.Author, other.Author); c != 0 {
		return c
	}
	if c := m.Published.Compare(other.Published); c != 0 {
		return c
	}
	if c := CompareNullULID(m.LicenseID, other.LicenseID); c != 0 {
		return c
	}
	if c := CompareNullModality(m.InputModality, other.InputModality); c != 0 {
		return c
	}
	if c := CompareNullModality(m.OutputModality, other.OutputModality); c != 0 {
		return c
	}
	if c := CompareNullJSONB(m.Architecture, other.Architecture); c != 0 {
		return c
	}
	if c := CompareNullString(m.Size, other.Size); c != 0 {
		return c
	}
	if c := CompareNullInt32(m.ContextSize, other.ContextSize); c != 0 {
		return c
	}
	if c := CompareNullJSONB(m.Parameters, other.Parameters); c != 0 {
		return c
	}
	if c := CompareNullCapability(m.Capabilities, other.Capabilities); c != 0 {
		return c
	}
	if c := CompareNullJSONB(m.Pricing, other.Pricing); c != 0 {
		return c
	}
	if c := CompareNullFloat64(m.InputCost, other.InputCost); c != 0 {
		return c
	}
	if c := CompareNullFloat64(m.OutputCost, other.OutputCost); c != 0 {
		return c
	}
	if c := CompareNullInt32(m.TPMLimit, other.TPMLimit); c != 0 {
		return c
	}
	if c := CompareNullInt32(m.RPMLimit, other.RPMLimit); c != 0 {
		return c
	}
	if c := CompareNullJSONB(m.Limits, other.Limits); c != 0 {
		return c
	}
	if c := CompareNullBool(m.IsModerated, other.IsModerated); c != 0 {
		return c
	}
	if c := CompareNullJSONB(m.EnergyUsage, other.EnergyUsage); c != 0 {
		return c
	}
	if c := CompareInt64(int64(m.APIType), int64(other.APIType)); c != 0 {
		return c
	}
	if c := CompareNullString(m.Endpoint, other.Endpoint); c != 0 {
		return c
	}
	if c := CompareInt64(int64(m.AuthType), int64(other.AuthType)); c != 0 {
		return c
	}
	if c := CompareNullULID(m.Credentials, other.Credentials); c != 0 {
		return c
	}
	if c := CompareNullULID(m.UsageID, other.UsageID); c != 0 {
		return c
	}
	if c := m.Created.Compare(other.Created); c != 0 {
		return c
	}
	return m.Modified.Compare(other.Modified)
}

// Equal reports whether two Model values are field-for-field identical,
// excluding in-memory association fields.
func (m *Model) Equal(other *Model) bool {
	if m == nil || other == nil {
		return m == other
	}
	return m.BaseModel.Equal(other.BaseModel) &&
		CompareNullULID(m.ProviderID, other.ProviderID) == 0 &&
		m.ProviderName == other.ProviderName &&
		m.Name == other.Name &&
		m.Slug == other.Slug &&
		m.Description == other.Description &&
		m.Links.Equal(other.Links) &&
		m.Author == other.Author &&
		m.Published.Equal(other.Published) &&
		CompareNullULID(m.LicenseID, other.LicenseID) == 0 &&
		m.InputModality == other.InputModality &&
		m.OutputModality == other.OutputModality &&
		m.Architecture.Equal(other.Architecture) &&
		m.Size == other.Size &&
		m.ContextSize == other.ContextSize &&
		m.Parameters.Equal(other.Parameters) &&
		m.Capabilities == other.Capabilities &&
		m.Pricing.Equal(other.Pricing) &&
		m.InputCost == other.InputCost &&
		m.OutputCost == other.OutputCost &&
		m.TPMLimit == other.TPMLimit &&
		m.RPMLimit == other.RPMLimit &&
		m.Limits.Equal(other.Limits) &&
		m.IsModerated == other.IsModerated &&
		m.EnergyUsage.Equal(other.EnergyUsage) &&
		m.APIType == other.APIType &&
		m.Endpoint == other.Endpoint &&
		m.AuthType == other.AuthType &&
		CompareNullULID(m.Credentials, other.Credentials) == 0 &&
		CompareNullULID(m.UsageID, other.UsageID) == 0
}

// MetadataEqual reports whether catalog-synced metadata matches between this model and other.
// Store-owned fields such as credentials and usage are ignored.
func (m *Model) MetadataEqual(other *Model) bool {
	if m == nil || other == nil {
		return m == other
	}

	return m.Name == other.Name &&
		m.Slug == other.Slug &&
		m.Description == other.Description &&
		m.Author == other.Author &&
		m.Published.Equal(other.Published) &&
		m.LicenseID == other.LicenseID &&
		m.InputModality == other.InputModality &&
		m.OutputModality == other.OutputModality &&
		m.Architecture.Equal(other.Architecture) &&
		m.Size == other.Size &&
		m.ContextSize == other.ContextSize &&
		m.Parameters.Equal(other.Parameters) &&
		m.Capabilities == other.Capabilities &&
		m.Pricing.Equal(other.Pricing) &&
		m.InputCost == other.InputCost &&
		m.OutputCost == other.OutputCost &&
		m.TPMLimit == other.TPMLimit &&
		m.RPMLimit == other.RPMLimit &&
		m.Limits.Equal(other.Limits) &&
		m.IsModerated == other.IsModerated &&
		m.EnergyUsage.Equal(other.EnergyUsage) &&
		m.APIType == other.APIType &&
		m.Endpoint == other.Endpoint &&
		m.AuthType == other.AuthType &&
		m.Links.Equal(other.Links) &&
		m.Restricted == other.Restricted
}

// DecodeParameters unmarshals model parameter JSON, accepting both the current
// catalog.Parameters array shape and the legacy object wrapper used before the
// external horizon package switch:
//
//	{"parameters":[...], "capabilities":[...]}
func DecodeParameters(raw []byte) (values catalog.Parameters, err error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, nil
	}

	// Current shape is a JSON array of Parameter objects.
	if trimmed[0] == '[' {
		if err = json.Unmarshal(trimmed, &values); err != nil {
			return nil, err
		}
		return values, nil
	}

	// Legacy shape wrapped the parameter list in an object.
	var legacy struct {
		Parameters []catalog.Parameter `json:"parameters"`
	}
	if err = json.Unmarshal(trimmed, &legacy); err != nil {
		return nil, err
	}
	return catalog.Parameters(legacy.Parameters), nil
}

// DecodeParameters returns the model's documented parameter controls.
func (m *Model) DecodeParameters() (catalog.Parameters, error) {
	if !m.Parameters.Valid {
		return nil, nil
	}
	return DecodeParameters(m.Parameters.JSONB)
}

// Return the unique parameters for the model.
func (m *Model) ParameterValues() (params map[string]catalog.Parameter, err error) {
	var values catalog.Parameters
	if values, err = m.DecodeParameters(); err != nil {
		return nil, err
	}

	params = make(map[string]catalog.Parameter, len(values))
	for _, value := range values {
		params[value.Tag] = value
	}

	return params, nil
}

// Validate the model's specified modalities.
func (m *Model) ValidateModalities(inputModality, outputModality modality.Modality) (err error) {
	var unsupported []string
	if m.InputModality.Valid {
		if missing := inputModality &^ m.InputModality.Modality; missing != 0 {
			unsupported = append(unsupported, fmt.Sprintf("%s input", missing.String()))
		}
	} else if !inputModality.IsZero() {
		unsupported = append(unsupported, fmt.Sprintf("%s input", inputModality.String()))
	}

	if m.OutputModality.Valid {
		if missing := outputModality &^ m.OutputModality.Modality; missing != 0 {
			unsupported = append(unsupported, fmt.Sprintf("%s output", missing.String()))
		}
	} else if !outputModality.IsZero() {
		unsupported = append(unsupported, fmt.Sprintf("%s output", outputModality.String()))
	}

	if len(unsupported) > 0 {
		modalityLabel := "modality"
		if len(unsupported) > 1 {
			modalityLabel = "modalities"
		}
		return errors.ModalityMismatchError(fmt.Sprintf(
			"model %q does not support %s",
			m.Name,
			strings.Join(unsupported, " or "),
		) + " " + modalityLabel)
	}

	return nil
}

//============================================================================
// Resource and Identifiers
//============================================================================

func (m *Model) Resource() resource.Resource {
	return resource.Model
}

func (m *Model) Identifiers() []sql.NamedArg {
	if !m.ID.IsZero() {
		return []sql.NamedArg{
			{Name: "id", Value: m.ID},
		}
	}
	if m.Slug != "" {
		return []sql.NamedArg{
			{Name: "slug", Value: m.Slug},
		}
	}

	// Store should return an error if no identifier is provided.
	return nil
}

func (m *Model) SetIdentifier(id any) {
	switch id := id.(type) {
	case ulid.ULID:
		m.ID = id
	case string:
		m.Slug = id
	default:
		panic(fmt.Sprintf("invalid identifier type: %T", id))
	}
}

//============================================================================
// Governance Methods
//============================================================================

func (m *Model) ContextSizeValue() (int32, bool) {
	if !m.ContextSize.Valid {
		return 0, false
	}
	return m.ContextSize.Int32, true
}

func (m *Model) InputCostValue() (float64, bool) {
	if !m.InputCost.Valid {
		return 0, false
	}
	return m.InputCost.Float64, true
}

func (m *Model) OutputCostValue() (float64, bool) {
	if !m.OutputCost.Valid {
		return 0, false
	}
	return m.OutputCost.Float64, true
}

func (m *Model) LicenseName() string {
	if m.License == nil {
		return ""
	}
	return m.License.Name
}

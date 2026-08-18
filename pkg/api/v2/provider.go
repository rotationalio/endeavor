package api

// Provider API types and conversions for storev2 providers.

import (
	"net/http"
	"strings"
	"time"

	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/coffer/credentials"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/client/auth"
	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	"go.rtnl.ai/endeavor/pkg/slugify"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Provider
//=============================================================================

// Provider is the API representation of a storev2 provider.
type Provider struct {
	DTO
	Name          string             `json:"name"`
	Slug          string             `json:"slug,omitzero"`
	Link          string             `json:"link,omitzero"`
	Description   string             `json:"description,omitzero"`
	ProviderType  types.ProviderType `json:"provider_type,omitzero"`
	Endpoint      string             `json:"endpoint"`
	APIType       types.APIType      `json:"api_type,omitzero"`
	CatalogURL    string             `json:"catalog_url"`
	ImagesURL     string             `json:"images_url"`
	CatalogCached time.Time          `json:"catalog_cached,omitzero"`
	AuthType      auth.Type          `json:"auth_type,omitzero"`
	Extra         NestedJSON         `json:"extra,omitempty"`
	Usage         *Usage             `json:"usage,omitempty"`
	Status        types.Status       `json:"status,omitzero"`
	IsDefault     bool               `json:"is_default"`
}

// NewProvider converts a store provider into an API provider.
func NewProvider(p *models.Provider) *Provider {
	if p == nil {
		return nil
	}

	out := &Provider{
		DTO:           DTO{ID: p.ID, Created: p.Created.Time(), Modified: p.Modified.Time()},
		Name:          p.Name,
		Slug:          p.Slug,
		Link:          stringValue(p.Link),
		Description:   stringValue(p.Description),
		ProviderType:  p.ProviderType,
		Endpoint:      p.Endpoint,
		APIType:       p.APIType,
		CatalogURL:    p.CatalogURL,
		ImagesURL:     p.ImagesURL,
		CatalogCached: p.CatalogCached.Time(),
		Extra:         jsonValue(p.Extra),
		Status:        p.Status,
		IsDefault:     p.IsDefault,
	}

	return out
}

// Normalize trims user-controlled string fields before validation or conversion.
func (p *Provider) Normalize() {
	if p == nil {
		return
	}

	p.Name = strings.TrimSpace(p.Name)
	p.Slug = strings.TrimSpace(p.Slug)
	p.Link = strings.TrimSpace(p.Link)
	p.Description = strings.TrimSpace(p.Description)
	p.Endpoint = strings.TrimSpace(p.Endpoint)
	p.CatalogURL = strings.TrimSpace(p.CatalogURL)
	p.ImagesURL = strings.TrimSpace(p.ImagesURL)
}

// Model converts the API provider payload into a store provider.
func (p *Provider) Model() (*models.Provider, error) {
	if p == nil {
		return nil, nil
	}

	p.Normalize()

	out := &models.Provider{
		BaseModel:     tidal.BaseModel{ID: p.ID, Created: fields.Time(p.Created), Modified: fields.Time(p.Modified)},
		Name:          p.Name,
		Slug:          p.Slug,
		Link:          nullString(p.Link),
		Description:   nullString(p.Description),
		ProviderType:  p.ProviderType,
		Endpoint:      p.Endpoint,
		APIType:       p.APIType,
		CatalogURL:    p.CatalogURL,
		ImagesURL:     p.ImagesURL,
		CatalogCached: fields.Time(p.CatalogCached),
		Extra:         nullJSON(p.Extra),
		IsDefault:     p.IsDefault,
	}

	return out, nil
}

// Validate checks provider payload constraints for update requests.
// NOTE: this method is only used on update requests and when adding providers from the
// CLI or the environment. On API create, the ProviderCreateForm is used for validation.
func (p *Provider) Validate(method string) (err error) {
	p.Normalize()
	err = p.DTO.Validate(method)

	if p.Name == "" {
		err = errors.ValidationError(err, errors.MissingField("name"))
	}
	if p.Endpoint == "" {
		err = errors.ValidationError(err, errors.MissingField("endpoint"))
	}
	if p.CatalogURL == "" {
		err = errors.ValidationError(err, errors.MissingField("catalog_url"))
	}
	if p.ImagesURL == "" {
		err = errors.ValidationError(err, errors.MissingField("images_url"))
	}
	if p.Usage != nil {
		err = errors.ValidationError(err, errors.ReadOnlyField("usage"))
	}
	if p.Status != types.StatusUnknown {
		err = errors.ValidationError(err, errors.ReadOnlyField("status"))
	}
	return err
}

// ProviderPatch is the PATCH request body. All fields are optional.
type ProviderPatch struct {
	Name         *string             `json:"name,omitempty"`
	Slug         *string             `json:"slug,omitempty"`
	Link         *string             `json:"link,omitempty"`
	Description  *string             `json:"description,omitempty"`
	ProviderType *types.ProviderType `json:"provider_type,omitempty"`
	Endpoint     *string             `json:"endpoint,omitempty"`
	APIType      *types.APIType      `json:"api_type,omitempty"`
	CatalogURL   *string             `json:"catalog_url,omitempty"`
	ImagesURL    *string             `json:"images_url,omitempty"`
	Extra        NestedJSON          `json:"extra,omitempty"`
	IsDefault    *bool               `json:"is_default,omitempty"`
}

// Merge applies optional fields from the PATCH body onto the current store provider.
func (p *ProviderPatch) Merge(provider *models.Provider) {
	if p == nil || provider == nil {
		return
	}

	if p.Name != nil {
		provider.Name = strings.TrimSpace(*p.Name)
	}
	if p.Slug != nil {
		provider.Slug = strings.TrimSpace(*p.Slug)
	}
	if p.Link != nil {
		provider.Link = nullString(strings.TrimSpace(*p.Link))
	}
	if p.Description != nil {
		provider.Description = nullString(strings.TrimSpace(*p.Description))
	}
	if p.ProviderType != nil {
		provider.ProviderType = *p.ProviderType
	}
	if p.Endpoint != nil {
		provider.Endpoint = strings.TrimSpace(*p.Endpoint)
	}
	if p.APIType != nil {
		provider.APIType = *p.APIType
	}
	if p.CatalogURL != nil {
		provider.CatalogURL = strings.TrimSpace(*p.CatalogURL)
	}
	if p.ImagesURL != nil {
		provider.ImagesURL = strings.TrimSpace(*p.ImagesURL)
	}
	if !p.Extra.IsZero() {
		provider.Extra = nullJSON(p.Extra)
	}
	if p.IsDefault != nil {
		provider.IsDefault = *p.IsDefault
	}
}

// Validate checks only the fields present in the PATCH body.
func (p *ProviderPatch) Validate() (err error) {
	if p == nil {
		return nil
	}

	if p.Name == nil && p.Slug == nil && p.Link == nil && p.Description == nil &&
		p.ProviderType == nil && p.Endpoint == nil && p.APIType == nil &&
		p.CatalogURL == nil && p.ImagesURL == nil && p.Extra.IsZero() && p.IsDefault == nil {
		err = errors.ValidationError(err, errors.MissingField("provider"))
	}

	if p.Name != nil && strings.TrimSpace(*p.Name) == "" {
		err = errors.ValidationError(err, errors.MissingField("name"))
	}
	if p.Endpoint != nil && strings.TrimSpace(*p.Endpoint) == "" {
		err = errors.ValidationError(err, errors.MissingField("endpoint"))
	}
	if p.CatalogURL != nil && strings.TrimSpace(*p.CatalogURL) == "" {
		err = errors.ValidationError(err, errors.MissingField("catalog_url"))
	}
	if p.ImagesURL != nil && strings.TrimSpace(*p.ImagesURL) == "" {
		err = errors.ValidationError(err, errors.MissingField("images_url"))
	}
	if p.Slug != nil {
		if serr := slugify.Validate(strings.TrimSpace(*p.Slug)); serr != nil {
			err = errors.ValidationError(err, errors.IncorrectField("slug", serr.Error()))
		}
	}
	if p.IsDefault != nil && !*p.IsDefault {
		err = errors.ValidationError(err, errors.IncorrectField("is_default", "must be true when specified"))
	}

	return err
}

// URL returns the URL for a provider.
func (p *Provider) URL(deleted bool) string {
	switch {
	case deleted && !p.ID.IsZero():
		return "/v2/providers/" + p.ID.String()
	case p.Slug != "":
		return "/v2/providers/" + p.Slug
	case !p.ID.IsZero():
		return "/v2/providers/" + p.ID.String()
	default:
		return "#undef"
	}
}

//=============================================================================
// Provider List
//=============================================================================

// ProviderList is the paginated list response for providers.
type ProviderList struct {
	Page      *paging.Page `json:"page"`
	Providers []*Provider  `json:"providers"`
}

// ProviderListQuery binds list query parameters for providers.
type ProviderListQuery struct {
	paging.PageQuery
}

// NewProviderList builds a paginated provider list response.
func NewProviderList(providers []*models.Provider, query *paging.PageQuery) *ProviderList {
	out := &ProviderList{
		Page:      paging.NewPage(query),
		Providers: make([]*Provider, 0, len(providers)),
	}

	for _, p := range providers {
		if p == nil {
			continue
		}
		out.Providers = append(out.Providers, NewProvider(p))
	}

	return out
}

//=============================================================================
// Provider Create Form
//=============================================================================

// ProviderCreateForm is the API payload for provider creates that require
// credentials to be provided. Use [Provider] for updates to providers
// and [ProviderCredentialUpdate] for updates to credentials.
type ProviderCreateForm struct {
	Provider
	Credential *ProviderCredentialCreateForm `json:"credential"`
}

// Normalize trims user-controlled create form fields before validation.
func (p *ProviderCreateForm) Normalize() {
	if p == nil {
		return
	}

	p.Provider.Normalize()
	if p.Credential != nil {
		p.Credential.Normalize()
	}
}

// Validate checks provider create form constraints.
func (p *ProviderCreateForm) Validate(method string) (err error) {
	// NOTE: the provider create form is only allowed on POST requests.
	if method != http.MethodPost {
		return errors.ValidationError(err, errors.ReadOnlyField("provider"))
	}

	if p == nil {
		return errors.ValidationError(err, errors.MissingField("provider"))
	}

	p.Normalize()
	err = p.Provider.Validate(method)

	if p.Credential == nil {
		err = errors.ValidationError(err, errors.MissingField("credential"))
	} else {
		err = errors.SubfieldValidationError(err, p.Credential.Validate(method), "credential")
	}

	return err
}

// Model converts the provider create form into a provider model.
func (p *ProviderCreateForm) Model() (*models.Provider, error) {
	if p == nil {
		return nil, nil
	}

	return p.Provider.Model()
}

//=============================================================================
// ProviderCredential
//=============================================================================

// ProviderCredential is the API representation of a provider credentials row.
type ProviderCredential struct {
	ProviderID ulid.ULID    `json:"provider_id"`
	SecretID   ulid.ULID    `json:"secret_id"`
	Name       string       `json:"name"`
	AuthType   auth.Type    `json:"auth_type,omitzero"`
	IsDefault  bool         `json:"is_default"`
	SelfHosted bool         `json:"self_hosted"`
	LastUsed   time.Time    `json:"last_used,omitzero"`
	Created    time.Time    `json:"created,omitzero"`
	Modified   time.Time    `json:"modified,omitzero"`
	Status     types.Status `json:"status,omitzero"`
}

// NewProviderCredential converts a store credential row into an API credential.
func NewProviderCredential(p *models.ProviderCredential) *ProviderCredential {
	if p == nil {
		return nil
	}

	return &ProviderCredential{
		ProviderID: p.ProviderID,
		SecretID:   p.SecretID,
		Name:       p.Name,
		AuthType:   p.AuthType,
		IsDefault:  p.IsDefault,
		SelfHosted: p.SelfHosted,
		LastUsed:   p.LastUsed.Time(),
		Created:    p.Created.Time(),
		Modified:   p.Modified.Time(),
		Status:     p.Status,
	}
}

// Normalize trims user-controlled credential metadata before validation.
func (p *ProviderCredential) Normalize() {
	if p == nil {
		return
	}

	p.Name = strings.TrimSpace(p.Name)
}

//=============================================================================
// Provider Credential Create Form
//=============================================================================

// ProviderCredentialCreateForm is the API payload for provider credential create.
type ProviderCredentialCreateForm struct {
	ProviderCredential
	Credentials *credentials.Credentials `json:"credentials"`
}

// Normalize trims user-controlled credential metadata before validation.
func (p *ProviderCredentialCreateForm) Normalize() {
	if p == nil {
		return
	}

	p.ProviderCredential.Normalize()
	if p.Name == "" {
		p.Name = "Provider Credential"
	}
}

// Model converts an API provider credential payload into a store row.
func (p *ProviderCredentialCreateForm) Model(providerID, secretID ulid.ULID) *models.ProviderCredential {
	if p == nil {
		return nil
	}

	p.Normalize()

	return &models.ProviderCredential{
		ProviderID: providerID,
		SecretID:   secretID,
		Name:       p.Name,
		AuthType:   p.Credentials.Type(),
		IsDefault:  p.IsDefault,
		SelfHosted: p.SelfHosted,
	}
}

// Validate checks provider credential create payload constraints.
func (p *ProviderCredentialCreateForm) Validate(method string) (err error) {
	// NOTE: the provider credential create form is only allowed on POST requests.
	if method != http.MethodPost {
		return errors.ValidationError(err, errors.ReadOnlyField("provider_credential"))
	}

	p.Normalize()

	if p.AuthType != auth.TypeUnknown {
		err = errors.ValidationError(err, errors.ReadOnlyField("auth_type"))
	}
	if !p.LastUsed.IsZero() {
		err = errors.ValidationError(err, errors.ReadOnlyField("last_used"))
	}
	if !p.Created.IsZero() {
		err = errors.ValidationError(err, errors.ReadOnlyField("created"))
	}
	if !p.Modified.IsZero() {
		err = errors.ValidationError(err, errors.ReadOnlyField("modified"))
	}
	if p.Status != types.StatusUnknown {
		err = errors.ValidationError(err, errors.ReadOnlyField("status"))
	}
	if p.Name == "" {
		err = errors.ValidationError(err, errors.MissingField("name"))
	}

	if p.Credentials == nil {
		err = errors.ValidationError(err, errors.MissingField("credentials"))
	} else {
		err = errors.SubfieldValidationError(err, p.Credentials.ValidateFor("credentials"), "credentials")
	}

	return err
}

//=============================================================================
// Provider Credential Update (PUT)
//=============================================================================

// ProviderCredentialUpdate is the API payload for provider credential PUT updates.
type ProviderCredentialUpdate struct {
	Name      string `json:"name,omitempty"`
	IsDefault bool   `json:"is_default"`
}

// Normalize trims user-controlled update fields before validation.
func (p *ProviderCredentialUpdate) Normalize() {
	if p == nil {
		return
	}

	p.Name = strings.TrimSpace(p.Name)
}

// Apply replaces mutable metadata on the store credential row.
func (p *ProviderCredentialUpdate) Apply(credential *models.ProviderCredential) {
	if p == nil || credential == nil {
		return
	}

	p.Normalize()
	if p.Name != "" {
		credential.Name = p.Name
	}
	credential.IsDefault = p.IsDefault
}

// Validate checks provider credential PUT payload constraints.
func (p *ProviderCredentialUpdate) Validate(method string) (err error) {
	if method != http.MethodPut {
		return errors.ValidationError(err, errors.ReadOnlyField("provider_credential"))
	}

	p.Normalize()
	if p.Name == "" && !p.IsDefault {
		err = errors.ValidationError(err,
			errors.MissingField("name"),
			errors.MissingField("is_default"),
		)
	}
	return err
}

//=============================================================================
// Provider Credential Patch (PATCH)
//=============================================================================

// ProviderCredentialPatch is the PATCH request body. All fields are optional.
type ProviderCredentialPatch struct {
	Name      *string `json:"name,omitempty"`
	IsDefault *bool   `json:"is_default,omitempty"`
}

// Merge applies optional fields from the PATCH body onto the current store credential.
func (p *ProviderCredentialPatch) Merge(credential *models.ProviderCredential) {
	if p == nil || credential == nil {
		return
	}

	if p.Name != nil {
		if name := strings.TrimSpace(*p.Name); name != "" {
			credential.Name = name
		}
	}
	if p.IsDefault != nil {
		credential.IsDefault = *p.IsDefault
	}
}

// Validate checks only the fields present in the PATCH body.
func (p *ProviderCredentialPatch) Validate(method string) (err error) {
	if method != http.MethodPatch {
		return errors.ValidationError(err, errors.ReadOnlyField("provider_credential"))
	}

	if p == nil || (p.Name == nil && p.IsDefault == nil) {
		return errors.ValidationError(err, errors.MissingField("provider_credential"))
	}

	if p.Name != nil && strings.TrimSpace(*p.Name) == "" {
		err = errors.ValidationError(err, errors.MissingField("name"))
	}
	if p.IsDefault != nil && !*p.IsDefault {
		err = errors.ValidationError(err, errors.IncorrectField("is_default", "must be true when specified"))
	}

	return err
}

//=============================================================================
// Provider Credential List
//=============================================================================

// ProviderCredentialList is a paginated list response for provider credentials.
type ProviderCredentialList struct {
	Page        *paging.Page          `json:"page"`
	ProviderID  ulid.ULID             `json:"provider_id"`
	Credentials []*ProviderCredential `json:"credentials"`
}

// ProviderCredentialListQuery binds list query parameters for provider credentials.
type ProviderCredentialListQuery struct {
	paging.PageQuery
}

// NewProviderCredentialList builds a paginated provider credentials response.
func NewProviderCredentialList(rows []*models.ProviderCredential, query *paging.PageQuery) *ProviderCredentialList {
	out := &ProviderCredentialList{
		Page:        paging.NewPage(query),
		Credentials: make([]*ProviderCredential, 0, len(rows)),
	}

	if len(rows) > 0 && rows[0] != nil {
		out.ProviderID = rows[0].ProviderID
	}

	for _, row := range rows {
		if row == nil {
			continue
		}
		out.Credentials = append(out.Credentials, NewProviderCredential(row))
	}

	return out
}

// URL returns the URL for a provider credential list.
func (p *ProviderCredential) URL(deleted bool) string {
	return "/v2/providers/" + p.ProviderID.String() + "/credentials/" + p.SecretID.String()
}

//=============================================================================
// Provider Select
//=============================================================================

// ProviderSelect is a select option for a provider type.
type ProviderSelect struct {
	Value string `json:"value"`
	Name  string `json:"name"`
}

// The response for available provider-type select options.
type ProviderSelectList struct {
	Providers []*ProviderSelect `json:"providers"`
}

// The provider types that are available for selection.
// NOTE: update this list when new provider types become available!
var AvailableProviderTypes = [1]types.ProviderType{
	// NOTE: No unknown or mock provider types here, only concrete provider types.
	// TODO: re-enable the OpenAI and compatible providers once they have been fixed and tested; update the '1' above as well
	// types.ProviderTypeOpenAI,
	// types.ProviderTypeOpenAICompatible,
	types.ProviderTypeOpenRouter,
}

// Returns provider-type select options.
// NOTE: the handler only initiates this list one when the route is created and then
// serializes the data so that the response is cached. The only time this select list
// will change is when the AvailableProviderTypes list is updated.
func NewProviderSelectList() *ProviderSelectList {
	out := &ProviderSelectList{Providers: make([]*ProviderSelect, 0)}
	for _, providerType := range AvailableProviderTypes {
		out.Providers = append(out.Providers, &ProviderSelect{
			Value: providerType.String(),
			Name:  providerType.DisplayName(),
		})
	}

	return out
}

//=============================================================================
// Provider Defaults
//=============================================================================

// Provider defaults and options for a provider type.
type ProviderDefaultOptions struct {
	Name         string
	Link         string
	ProviderType types.ProviderType
	Endpoint     string
	CatalogURL   string
	ImagesURL    string
	APITypes     []types.APIType // first is the default
	AuthTypes    []auth.Type     // first is the default
}

// Returns a default provider for a given [types.ProviderType]. Slugs are not
// set; they will be generated by the database from the name or the caller may
// set it. The description is set to the current date and time in RFC3339
// format. Fields that are included are defaults; other choices may be supported
// by the provider type. If the provider type is not supported, nil is returned.
//
// NOTE: if the AvailableProviderTypes list is updated, then this function must be
// updated to return the defaults for the new provider type.
//
// NOTE: the handler only initiates this list one when the route is created and then
// serializes the data so that the response is cached. The only time this select list
// will change is when the AvailableProviderTypes list is updated.
func DefaultProviderOptions(providerType types.ProviderType) (o *ProviderDefaultOptions) {
	return &ProviderDefaultOptions{
		Name:         providerType.DisplayName(),
		Link:         providerType.Link(),
		ProviderType: providerType,
		Endpoint:     providerType.Endpoint(),
		CatalogURL:   providerType.CatalogURL(),
		ImagesURL:    providerType.ImagesURL(),
		APITypes:     providerType.SupportedAPITypes(),
		AuthTypes:    providerType.SupportedAuthTypes(),
	}
}

// Converts a provider default options into an API provider. Uses the default
// options for the provider type.
func (o *ProviderDefaultOptions) APIModel() *Provider {
	return &Provider{
		Name:         o.Name,
		Link:         o.Link,
		Description:  "Created " + time.Now().Format(time.RFC1123),
		ProviderType: o.ProviderType,
		Endpoint:     o.Endpoint,
		APIType:      o.APITypes[0],
		CatalogURL:   o.CatalogURL,
		ImagesURL:    o.ImagesURL,
		AuthType:     o.AuthTypes[0],
	}
}

// Converts a provider default options into a provider model. Uses the default
// options for the provider type.
func (o *ProviderDefaultOptions) Model() *models.Provider {
	return &models.Provider{
		Name:         o.Name,
		Link:         nullString(o.Link),
		Description:  nullString("Created " + time.Now().Format(time.RFC1123)),
		ProviderType: o.ProviderType,
		Endpoint:     o.Endpoint,
		APIType:      o.APITypes[0],
		CatalogURL:   o.CatalogURL,
		ImagesURL:    o.ImagesURL,
	}
}

//=============================================================================
// Provider Status Response
//=============================================================================

// ProviderStatusResponse is the result of a provider connectivity or catalog operation.
type ProviderStatusResponse struct {
	Success bool         `json:"success"`
	Status  types.Status `json:"status"`
	Error   string       `json:"error,omitempty"`
}

// NewProviderStatusResponse builds a provider status response from a status and optional error.
func NewProviderStatusResponse(status types.Status, err error) ProviderStatusResponse {
	resp := ProviderStatusResponse{Success: err == nil, Status: status}
	if err != nil {
		resp.Error = err.Error()
	}
	return resp
}

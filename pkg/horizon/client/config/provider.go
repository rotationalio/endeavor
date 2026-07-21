package config

import (
	"net/url"

	"go.rtnl.ai/endeavor/pkg/horizon/client/auth"
	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	"go.rtnl.ai/endeavor/pkg/horizon/errors"
	"go.rtnl.ai/ulid"
)

// Provider is the configuration for a Horizon provider client.
type Provider struct {
	ID                ulid.ULID          `json:"id" yaml:"id" msg:"id"`                                                          // The ID of the provider
	Name              string             `json:"name" yaml:"name" msg:"name"`                                                    // The name of the provider
	APIType           types.APIType      `json:"api_type" yaml:"api_type" msg:"api_type"`                                        // The API type of the provider
	InferenceEndpoint string             `json:"inference_endpoint" yaml:"inference_endpoint" msg:"inference_endpoint"`          // The inference endpoint URL of the provider
	ProviderType      types.ProviderType `json:"provider_type" yaml:"provider_type" msg:"provider_type"`                         // The provider type of the provider
	CatalogEndpoint   string             `json:"catalog_endpoint" yaml:"catalog_endpoint" msg:"catalog_endpoint"`                // The catalog endpoint URL of the provider
	Credentials       auth.Credential    `json:"credentials,omitempty" yaml:"credentials,omitempty" msg:"credentials,omitempty"` // The optional credentials of the provider

	// Cached URLs

	inference *url.URL
	catalog   *url.URL
}

// Checks that the provider configuration is valid.
func (p *Provider) Validate() error {
	// Require an ID.
	if p.ID.IsZero() {
		return errors.ErrInvalidID
	}

	// Require API type and inference endpoint.
	if p.APIType == types.APITypeUnknown {
		return errors.ErrUnsupportedAPIType
	}
	if _, err := url.Parse(p.InferenceEndpoint); err != nil {
		return errors.Join(errors.ErrInvalidInferenceEndpoint, err)
	}

	// Require provider type and catalog endpoint.
	if p.ProviderType == types.ProviderTypeUnknown {
		return errors.ErrUnsupportedProviderType
	}
	if _, err := url.Parse(p.CatalogEndpoint); err != nil {
		return errors.Join(errors.ErrInvalidCatalogEndpoint, err)
	}

	// Require credentials is not unknown and is valid.
	if p.Credentials == nil || p.Credentials.Type() == auth.TypeUnknown {
		return errors.ErrInvalidCredentials
	}
	if err := p.Credentials.Validate(); err != nil {
		return errors.Join(errors.ErrInvalidCredentials, err)
	}

	return nil
}

// InferenceURL returns the inference endpoint URL; if the URL is not valid, returns nil.
func (p *Provider) InferenceURL() *url.URL {
	if p.inference == nil {
		p.inference, _ = url.Parse(p.InferenceEndpoint)
	}
	return p.inference
}

// CatalogURL returns the catalog endpoint URL; if the URL is not valid, returns nil.
func (p *Provider) CatalogURL() *url.URL {
	if p.catalog == nil {
		p.catalog, _ = url.Parse(p.CatalogEndpoint)
	}
	return p.catalog
}

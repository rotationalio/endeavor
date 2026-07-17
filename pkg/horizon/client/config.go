package client

import (
	"errors"
	"net/url"
	"time"

	"go.rtnl.ai/endeavor/pkg/auth" // TODO: cannot import this from endeavor
	"go.rtnl.ai/endeavor/pkg/horizon/enum"
	"go.rtnl.ai/ulid"
)

const DefaultTimeout = 128 * time.Second

var (
	ErrInvalidInferenceEndpoint = errors.New("invalid inference endpoint")
	ErrInvalidCatalogEndpoint   = errors.New("invalid catalog endpoint")
)

// Configuration for a [Client].
type Config struct {
	ID                ulid.ULID         `json:"id" yaml:"id" msg:"id"`                                                 // The ID of the client
	Name              string            `json:"name" yaml:"name" msg:"name"`                                           // The name of the client
	APIType           enum.APIType      `json:"api_type" yaml:"api_type" msg:"api_type"`                               // The API type of the client
	InferenceEndpoint string            `json:"inference_endpoint" yaml:"inference_endpoint" msg:"inference_endpoint"` // The inference endpoint URL of the client
	ProviderType      enum.ProviderType `json:"provider_type" yaml:"provider_type" msg:"provider_type"`                // The provider type of the client
	CatalogEndpoint   string            `json:"catalog_endpoint" yaml:"catalog_endpoint" msg:"catalog_endpoint"`       // The catalog endpoint URL of the client
	Credentials       *auth.Credentials `json:"credentials" yaml:"credentials" msg:"credentials"`                      // The credentials for the client

	// Cached URLs

	inference *url.URL
	catalog   *url.URL
}

func (c *Config) Validate() error {
	if _, err := url.Parse(c.InferenceEndpoint); err != nil {
		return errors.Join(ErrInvalidInferenceEndpoint, err)
	}
	if _, err := url.Parse(c.CatalogEndpoint); err != nil {
		return errors.Join(ErrInvalidCatalogEndpoint, err)
	}
	return nil
}

// Returns the inference endpoint URL; if the URL is not valid, returns nil.
func (c *Config) InferenceURL() *url.URL {
	if c.inference == nil {
		c.inference, _ = url.Parse(c.InferenceEndpoint)
	}
	return c.inference
}

// Returns the catalog endpoint URL; if the URL is not valid, returns nil.
func (c *Config) CatalogURL() *url.URL {
	if c.catalog == nil {
		c.catalog, _ = url.Parse(c.CatalogEndpoint)
	}
	return c.catalog
}

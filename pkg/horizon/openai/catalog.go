package openrouter

import (
	"context"
	"net/url"

	"go.rtnl.ai/endeavor/pkg/auth"   // TODO: cannot import this from endeavor
	"go.rtnl.ai/endeavor/pkg/errors" // TODO: cannot import this from endeavor
	"go.rtnl.ai/endeavor/pkg/horizon"
)

type CatalogClient struct {
	url   *url.URL
	creds *auth.Credentials
}

func NewCatalogClient(url *url.URL, creds *auth.Credentials) (*CatalogClient, error) {
	return &CatalogClient{url: url, creds: creds}, nil
}

func (c *CatalogClient) FetchCatalog(_ context.Context) ([]horizon.Model, error) {
	// TODO: fetch and map OpenRouter model catalog to []horizon.Model
	return nil, errors.ErrUnimplemented
}

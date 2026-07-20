package openrouter

import (
	"context"
	"net/url"

	// TODO: cannot import this from endeavor
	"go.rtnl.ai/endeavor/pkg/errors" // TODO: cannot import this from endeavor
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/horizon/client"
)

type CatalogClient struct {
	url   *url.URL
	creds *client.Credentials
}

func NewCatalogClient(url *url.URL, creds *client.Credentials) (*CatalogClient, error) {
	return &CatalogClient{url: url, creds: creds}, nil
}

func (c *CatalogClient) FetchCatalog(_ context.Context) ([]horizon.Model, error) {
	// TODO: fetch and map OpenRouter model catalog to []horizon.Model
	return nil, errors.ErrNotImplemented
}

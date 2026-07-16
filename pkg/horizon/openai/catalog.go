package openai

import (
	"context"
	"net/url"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/client"
	"go.rtnl.ai/endeavor/pkg/store/models"
)

type CatalogClient struct {
	url   *url.URL
	creds *client.Credentials
}

func NewCatalogClient(catalogURL string, creds *client.Credentials) (*CatalogClient, error) {
	u, err := url.Parse(catalogURL)
	if err != nil {
		return nil, errors.ErrInvalidURL
	}
	if creds == nil {
		return nil, errors.ErrInvalidCredentials
	}
	return &CatalogClient{url: u, creds: creds}, nil
}

func (c *CatalogClient) FetchCatalog(_ context.Context) ([]models.Model, error) {
	// TODO: fetch and map OpenAI model catalog to []models.Model.
	return nil, errors.New("openai catalog: not implemented")
}

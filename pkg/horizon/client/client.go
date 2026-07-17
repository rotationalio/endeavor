package client

import (
	"context"
	"net/http"

	"go.rtnl.ai/endeavor/pkg/errors" // TODO: cannot import this from endeavor
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/horizon/factory"
)

// --- API Interfaces ---

// --- Client Implementation ---

type Client struct {
	config    Config
	inference horizon.InferenceAPI
	catalog   horizon.CatalogAPI
	http      *http.Client
}

// FIXME: remove all the external crap here, take just a config and maybe an http client and other options (use an Options here for this, so we can add more later easily)
func New(config Config, http *http.Client) (out *Client, err error) {
	inference, err := factory.NewInferenceClient(config)
	if err != nil {
		return nil, err
	}

	catalog, err := factory.NewCatalogClient(config)
	if err != nil {
		return nil, err
	}

	out = &Client{
		config:    config,
		inference: inference,
		catalog:   catalog,
		http:      http,
	}
	return out, nil
}

func (p *Client) Generate(ctx context.Context, req *horizon.Request) (*horizon.Response, error) {
	if p == nil || p.inference == nil {
		return nil, errors.ErrInferenceRequired
	}
	return p.inference.Generate(ctx, req)
}

func (p *Client) FetchCatalog(ctx context.Context) ([]horizon.Model, error) {
	if p == nil || p.catalog == nil {
		return nil, errors.ErrCatalogRequired
	}
	return p.catalog.FetchCatalog(ctx)
}

func (p *Client) CheckConnectivity(_ context.Context) error {
	// TODO: run basic inference and catalog connectivity checks and update the provider status in the database
	return nil
}

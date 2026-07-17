package horizon

import (
	"context"
)

type InferenceAPI interface {
	Generate(ctx context.Context, req *Request) (*Response, error)
}

type CatalogAPI interface {
	FetchCatalog(ctx context.Context) ([]Model, error)
}

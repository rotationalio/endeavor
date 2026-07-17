package mock

import (
	"context"
	"errors"

	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/store/models" // TODO: cannot import this from endeavor
)

var ErrMockNotImplemented = errors.New("mock function is not implemented")

//=============================================================================
// Mock Inference Client
//=============================================================================

type MockInferenceClient struct {
	Mock

	OnGenerate func(ctx context.Context, req *horizon.Request) (*horizon.Response, error)
}

// Calls [MockInferenceClient.OnGenerate] if it is set, otherwise returns [ErrMockNotImplemented].
func (m *MockInferenceClient) Generate(ctx context.Context, req *horizon.Request) (*horizon.Response, error) {
	if m != nil && m.OnGenerate != nil {
		m.call("Generate")
		return m.OnGenerate(ctx, req)
	}
	return nil, ErrMockNotImplemented
}

//=============================================================================
// Mock Catalog Client
//=============================================================================

type MockCatalogClient struct {
	Mock

	OnFetchCatalog func(ctx context.Context) ([]models.Model, error)
}

// Calls [MockCatalogClient.OnFetchCatalog] if it is set, otherwise returns [ErrMockNotImplemented].
func (m *MockCatalogClient) FetchCatalog(ctx context.Context) ([]models.Model, error) {
	if m != nil && m.OnFetchCatalog != nil {
		m.call("FetchCatalog")
		return m.OnFetchCatalog(ctx)
	}
	return nil, ErrMockNotImplemented
}

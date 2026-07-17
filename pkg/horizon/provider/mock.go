package provider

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
	OnGenerate func(ctx context.Context, req *horizon.Request) (*horizon.Response, error)

	calls map[string]int
}

func NewMockInferenceClient() *MockInferenceClient {
	return &MockInferenceClient{
		calls: make(map[string]int),
	}
}

// Returns the number of calls to the given method name.
func (m *MockInferenceClient) Calls(method string) int {
	if m == nil || m.calls == nil {
		return 0
	}
	return m.calls[method]
}

// Calls [MockInferenceClient.OnGenerate] if it is set, otherwise returns [ErrMockNotImplemented].
func (m *MockInferenceClient) Generate(ctx context.Context, req *horizon.Request) (*horizon.Response, error) {
	if m != nil && m.OnGenerate != nil {
		m.calls["Generate"]++
		return m.OnGenerate(ctx, req)
	}
	return nil, ErrMockNotImplemented
}

//=============================================================================
// Mock Catalog Client
//=============================================================================

type MockCatalogClient struct {
	OnFetchCatalog func(ctx context.Context) ([]models.Model, error)

	calls map[string]int
}

func NewMockCatalogClient() *MockCatalogClient {
	return &MockCatalogClient{
		calls: make(map[string]int),
	}
}

// Returns the number of calls to the given method name.
func (m *MockCatalogClient) Calls(method string) int {
	if m == nil || m.calls == nil {
		return 0
	}
	return m.calls[method]
}

// Calls [MockCatalogClient.OnFetchCatalog] if it is set, otherwise returns [ErrMockNotImplemented].
func (m *MockCatalogClient) FetchCatalog(ctx context.Context) ([]models.Model, error) {
	if m != nil && m.OnFetchCatalog != nil {
		m.calls["FetchCatalog"]++
		return m.OnFetchCatalog(ctx)
	}
	return nil, ErrMockNotImplemented
}

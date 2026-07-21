package catalog

import (
	"time"

	"go.rtnl.ai/endeavor/pkg/horizon/catalog/governance"
	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	"go.rtnl.ai/endeavor/pkg/horizon/modality"
)

// Model is the canonical catalog representation of a provider model. It contains
// display metadata normalized from provider wire formats and is the shape
// written to JSONB catalog columns in persistence adapters.
type Model struct {
	// TODO: add per-provider decoding into this type from the provider packages
	// TODO: complete implementation of this type as we build out the catalog package

	ProviderType types.ProviderType `json:"provider_type"`

	Name           string            `json:"name"`
	Slug           string            `json:"slug"`
	Description    string            `json:"description"`
	Author         string            `json:"author,omitempty"`
	Published      time.Time         `json:"published,omitzero"`
	InputModality  modality.Modality `json:"input_modality,omitzero"`
	OutputModality modality.Modality `json:"output_modality,omitzero"`
	Size           string            `json:"size,omitempty"`
	ContextSize    int32             `json:"context_size,omitempty"`

	Links        Links        `json:"links,omitempty"`
	Architecture Architecture `json:"architecture,omitempty"`
	Parameters   Parameters   `json:"parameters,omitempty"`
	Pricing      Pricing      `json:"pricing,omitempty"`
	Limits       Limits       `json:"limits,omitempty"`

	// If true, the model is restricted by the included governance policies.
	Restricted bool                `json:"restricted,omitempty"`
	Policies   []governance.Policy `json:"policies,omitempty"`

	// Denormalized scalars extracted during catalog normalization.
	InputCost   *float64 `json:"input_cost,omitempty"`
	OutputCost  *float64 `json:"output_cost,omitempty"`
	TPMLimit    *int32   `json:"tpm_limit,omitempty"`
	RPMLimit    *int32   `json:"rpm_limit,omitempty"`
	IsModerated *bool    `json:"is_moderated,omitempty"`
}

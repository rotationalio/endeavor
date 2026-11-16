package operations

import (
	"context"

	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/validation"
)

// Validates parent filters and converts matching generations to paginated API
// responses.
func ListGenerations(ctx context.Context, st *store.Store, in *api.GenerationListQuery) (*api.GenerationList, error) {
	if in == nil {
		in = &api.GenerationListQuery{}
	}

	if err := in.Validate(); err != nil {
		return nil, err
	}

	generations, err := st.ListGenerations(ctx, in.Filter("-created"))
	if err != nil {
		return nil, errors.Fmt("list generations: %w", err)
	}

	return api.NewGenerationList(generations, in), nil
}

// Loads generation details and the neighboring IDs used by the API representation.
func GetGeneration(ctx context.Context, st *store.Store, id ulid.ULID) (*api.Generation, error) {
	if id.IsZero() {
		return nil, errors.ValidationError(nil, validation.Missing("generation_id"))
	}

	var (
		generation *models.Generation
		previous   *models.Generation
		next       *models.Generation
	)
	if err := st.WithReadOnly(ctx, func(tx *store.Txn) error {
		var err error
		if generation, err = tx.RetrieveGeneration(id); err != nil {
			return err
		}
		previous, next, err = tx.RetrievePrevNextGenerations(generation)
		return err
	}); err != nil {
		return nil, errors.Fmt("get generation: %w", err)
	}

	out := api.NewGeneration(generation)
	if previous != nil {
		out.PrevID = previous.ID
	}
	if next != nil {
		out.NextID = next.ID
	}
	return out, nil
}

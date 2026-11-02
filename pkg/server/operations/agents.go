package operations

import (
	"context"
	"net/http"

	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

// Agent exposes the shared agent operations used by HTTP and MCP adapters.
var Agent agentOps

// agentOps has shared persistence methods for [api.Agent] for use with different
// API adapters.
type agentOps struct{}

// Create validates and persists an agent created from an API request.
func (agentOps) Create(ctx context.Context, st *store.Store, in api.AgentCreate) (*api.Agent, error) {
	out, err := in.API()
	if err != nil {
		return nil, err
	}
	out.Normalize()
	if err := out.Validate(http.MethodPost); err != nil {
		return nil, err
	}

	model, err := out.Model()
	if err != nil {
		return nil, err
	}
	if err := st.CreateAgent(ctx, model); err != nil {
		return nil, errors.Fmt("create agent: %w", err)
	}
	return api.NewAgent(model), nil
}

// Patch applies supplied fields to an agent selected by ULID or slug.
func (agentOps) Patch(ctx context.Context, st *store.Store, ulidOrSlug string, in api.AgentUpdate) (*api.Agent, error) {
	return updateAgent(ctx, st, ulidOrSlug, in, http.MethodPatch)
}

// Put replaces an agent's writable representation using AgentUpdate input.
func (agentOps) Put(ctx context.Context, st *store.Store, ulidOrSlug string, in api.AgentUpdate) (*api.Agent, error) {
	return updateAgent(ctx, st, ulidOrSlug, in, http.MethodPut)
}

// updateAgent applies an [api.AgentUpdate] to an agent selected by ULID or slug.
func updateAgent(ctx context.Context, st *store.Store, ulidOrSlug string, in api.AgentUpdate, method string) (out *api.Agent, err error) {
	identifier, err := parseULIDOrSlug(ulidOrSlug)
	if err != nil {
		return nil, err
	}

	err = st.WithTx(ctx, nil, func(tx *store.Txn) error {
		current, err := tx.RetrieveAgent(identifier)
		if err != nil {
			return errors.Fmt("retrieve agent: %w", err)
		}
		currentAPI := api.NewAgent(current)

		var updatedAPI *api.Agent
		if method == http.MethodPut {
			updatedAPI, err = in.Put(currentAPI)
		} else {
			if in.Empty() {
				out = currentAPI
				return nil
			}
			updatedAPI, err = in.Patch(currentAPI)
		}
		if err != nil {
			return err
		}
		updatedAPI.Normalize()
		if err := updatedAPI.ValidateUpdate(method); err != nil {
			return err
		}

		updated, err := updatedAPI.Model()
		if err != nil {
			return err
		}
		updated.ID = current.ID
		updated.Created = current.Created
		updated.UsageID = current.UsageID

		if current.BAOID.Valid {
			if updated.BAO == nil {
				// PUT removed the association. Keep the BAO record, but unlink it.
				if current.BAO == nil {
					return errors.New("agent BAO association is missing")
				}
				bao := *current.BAO
				bao.AgentID = ulid.NullULID{}
				if err := tx.UpdateBAO(&bao); err != nil {
					return errors.Fmt("unlink agent BAO: %w", err)
				}
				updated.BAOID = ulid.NullULID{}
			} else {
				if current.BAO == nil {
					return errors.New("agent BAO association is missing")
				}
				updated.BAOID = current.BAOID
				updated.BAO.ID = current.BAO.ID
				updated.BAO.Created = current.BAO.Created
			}
		}

		if err := tx.UpdateAgent(updated); err != nil {
			return errors.Fmt("update agent: %w", err)
		}
		out = api.NewAgent(updated)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// List returns API agent DTOs for the supplied store filter.
func (agentOps) List(ctx context.Context, st *store.Store, filters filter.ListFilter) ([]*api.Agent, error) {
	models, err := st.ListAgents(ctx, filters)
	if err != nil {
		return nil, errors.Fmt("list agents: %w", err)
	}
	out := make([]*api.Agent, 0, len(models))
	for _, model := range models {
		if model != nil {
			out = append(out, api.NewAgent(model))
		}
	}
	return out, nil
}

// Retrieve returns the agent selected by ULID or slug.
func (agentOps) Retrieve(ctx context.Context, st *store.Store, ulidOrSlug string) (*api.Agent, error) {
	identifier, err := parseULIDOrSlug(ulidOrSlug)
	if err != nil {
		return nil, err
	}
	model, err := st.RetrieveAgent(ctx, identifier)
	if err != nil {
		return nil, errors.Fmt("retrieve agent: %w", err)
	}
	return api.NewAgent(model), nil
}

// Delete removes the agent selected by ULID or slug.
func (agentOps) Delete(ctx context.Context, st *store.Store, ulidOrSlug string) error {
	identifier, err := parseULIDOrSlug(ulidOrSlug)
	if err != nil {
		return err
	}
	if err := st.DeleteAgent(ctx, identifier); err != nil {
		return errors.Fmt("delete agent: %w", err)
	}
	return nil
}

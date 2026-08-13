package server

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Environment Routes
//=============================================================================

// ListEnvironments returns a paginated list of environments.
func (s *Server) ListEnvironments(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err         error
		providerID  ulid.ULID
		in          api.EnvironmentListQuery
		out         []*models.Environment
		queryFilter *filter.Filter
	)

	// Parse URL parameters from the input request.
	if err = c.ShouldBindQuery(&in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse environment list query")
	}

	// Parse provider ID from URL parameters.
	if providerID, err = ulid.Parse(in.ProviderID); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse provider ID")
	}

	// Filter by provider ID.
	queryFilter = in.Filter(DefaultListOrder)
	if !providerID.IsZero() {
		queryFilter = queryFilter.Where("provider_id", filter.Eq, providerID)
	}

	// List environments.
	if out, err = s.store.ListEnvironments(ctx, queryFilter); err != nil {
		return s.ReplyStoreError(err, resource.Environment)
	}

	c.JSON(http.StatusOK, api.NewEnvironmentList(out, &in.PageQuery))
	return nil
}

// CreateEnvironment creates a new environment.
func (s *Server) CreateEnvironment(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err         error
		in          *api.Environment
		environment *models.Environment
	)

	// Bind request body to the environment model.
	in = &api.Environment{}
	if err = c.BindJSON(&in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse environment data")
	}

	// Validate the environment request.
	if err = in.Validate(c.Request.Method); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate environment data")
	}

	// Convert the API type to the environment database model.
	if environment, err = in.Model(); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process environment data")
	}

	// Create the environment in the store. Promote it after creation so the
	// uniqueness invariant is enforced by the same transaction.
	if err = s.store.WithTx(ctx, nil, func(tx *store.Txn) error {
		isDefault := environment.IsDefault
		environment.IsDefault = false
		if _, err = tx.CreateEnvironment(environment); err != nil {
			return err
		}
		if isDefault {
			if err = tx.SetDefaultEnvironment(environment.ID); err != nil {
				return err
			}
			environment.IsDefault = true
		}
		return nil
	}); err != nil {
		return s.ReplyStoreError(err, resource.Environment)
	}

	c.JSON(http.StatusCreated, api.NewEnvironment(environment))
	return nil
}

// RetrieveEnvironment returns a single environment by ID.
func (s *Server) RetrieveEnvironment(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err error
		id  any
		out *models.Environment
	)

	// Parse environment ID from URL parameters.
	if id, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	// Retrieve the environment from the store.
	if out, err = s.store.RetrieveEnvironment(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Environment)
	}

	c.JSON(http.StatusOK, api.NewEnvironment(out))
	return nil
}

// UpdateEnvironment updates an existing environment.
func (s *Server) UpdateEnvironment(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err         error
		id          any
		in          *api.Environment
		environment *models.Environment
	)

	// Parse environment ID from URL parameters.
	if id, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	// Bind request body to the environment model.
	in = &api.Environment{}
	if err = c.BindJSON(&in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse environment data")
	}

	// Validate the environment request.
	if err = in.Validate(c.Request.Method); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate environment data")
	}

	if environment, err = in.Model(); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process environment data")
	}
	environment.SetIdentifier(id)

	// Update the environment in the store and promote it when requested.
	if err = s.store.WithTx(ctx, nil, func(tx *store.Txn) error {
		if environment.IsDefault {
			if err = tx.SetDefaultEnvironment(environment.ID); err != nil {
				return err
			}
		}
		return tx.UpdateEnvironment(environment)
	}); err != nil {
		return s.ReplyStoreError(err, resource.Environment)
	}

	c.JSON(http.StatusOK, api.NewEnvironment(environment))
	return nil
}

// PatchEnvironment partially updates an existing environment.
func (s *Server) PatchEnvironment(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err         error
		id          any
		in          *api.EnvironmentPatch
		environment *models.Environment
	)

	if id, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	in = &api.EnvironmentPatch{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse environment patch")
	}
	if err = in.Validate(); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate environment patch")
	}

	if err = s.store.WithTx(ctx, nil, func(tx *store.Txn) error {
		if environment, err = tx.RetrieveEnvironment(id); err != nil {
			return err
		}

		in.Merge(environment)
		if environment.IsDefault {
			if err = tx.SetDefaultEnvironment(environment.ID); err != nil {
				return err
			}
		}
		return tx.UpdateEnvironment(environment)
	}); err != nil {
		return s.ReplyStoreError(err, resource.Environment)
	}

	c.JSON(http.StatusOK, api.NewEnvironment(environment))
	return nil
}

// DeleteEnvironment deletes an environment by ID.
func (s *Server) DeleteEnvironment(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err error
		id  any
	)

	if id, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	// Delete the environment from the store.
	if err = s.store.DeleteEnvironment(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Environment)
	}

	c.Status(http.StatusNoContent)
	return nil
}

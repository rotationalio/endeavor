package server

// JSON APIv2 model governance policy routes and handlers.

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/web"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Model Governance Policy Handlers
//=============================================================================

// ListModelGovernancePolicies returns a handler that lists governance policies.
// When providerScoped is true, results are limited to policies for the provider :id path param.
func (s *Server) ListModelGovernancePolicies(providerScoped bool) HandlerFunc {
	scoped := providerScoped
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		var (
			err      error
			in       *api.ModelGovernancePolicyListQuery
			policies []*models.ModelGovernancePolicy
		)

		in = &api.ModelGovernancePolicyListQuery{}
		if err = c.BindQuery(in); err != nil {
			return api.Error(http.StatusBadRequest, err, "could not parse governance policy list query")
		}

		if scoped {
			var (
				slugOrID   any
				providerID ulid.ULID
			)

			if slugOrID, herr = ParseIdentifier(c, "id"); herr != nil {
				return herr
			}

			if providerID, err = s.store.ProviderExists(ctx, slugOrID); err != nil {
				return s.ReplyStoreError(err, resource.Provider)
			}
			if providerID.IsZero() {
				return api.Error(http.StatusNotFound, errors.ErrNotFound, "provider not found")
			}

			in.ProviderID = providerID
			in.OnlyGlobal = false
		} else {
			// Global rules only show up in Global Catalog Rules tab.
			// Provider-scoped rules only show up in Provider Governance tab.
			in.OnlyGlobal = true
		}

		if policies, err = s.store.ListModelGovernancePolicies(ctx, in.Filter(DefaultListOrder)); err != nil {
			return s.ReplyStoreError(err, resource.ModelGovernancePolicy)
		}

		out := api.NewModelGovernancePolicyList(policies, &in.PageQuery)
		if scoped {
			out.ProviderID = in.ProviderID
		}
		c.Negotiate(http.StatusOK, gin.Negotiate{
			Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
			Data:     out,
			HTMLName: "workspace/governance/partials/governance_policy/list.html",
			HTMLData: scene.New(c).WithAPIData(out),
		})
		return nil
	}
}

// CreateModelGovernancePolicy creates a new governance policy.
func (s *Server) CreateModelGovernancePolicy(ctx context.Context, c *gin.Context) *errors.HTTPError {
	var (
		err    error
		in     *api.ModelGovernancePolicy
		policy *models.ModelGovernancePolicy
	)

	in = &api.ModelGovernancePolicy{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse governance policy data")
	}

	if err = in.ValidateCreate(); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate governance policy data")
	}

	if policy, err = in.Model(); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process governance policy data")
	}

	if err = s.store.CreateModelGovernancePolicy(ctx, policy); err != nil {
		return s.ReplyStoreError(err, resource.ModelGovernancePolicy)
	}

	if htmx.IsHTMXRequest(c) {
		htmx.TriggerCreateEvent(c, resource.ModelGovernancePolicy)
		return nil
	}

	c.JSON(http.StatusCreated, api.NewModelGovernancePolicy(policy))
	return nil
}

const (
	modelGovernancePolicyDetailTemplate = "workspace/governance/partials/governance_policy/input.html"
	modelGovernancePolicyEditTemplate   = "workspace/governance/partials/governance_policy/edit.html"
	modelGovernancePolicyDeleteTemplate = "components/modals/delete.html"
)

// RetrieveModelGovernancePolicy returns a handler that retrieves a governance policy by ID.
func (s *Server) RetrieveModelGovernancePolicy(htmlName string) HandlerFunc {
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		var (
			err    error
			id     ulid.ULID
			policy *models.ModelGovernancePolicy
			out    *api.ModelGovernancePolicy
		)

		if id, herr = ParseULID(c, "id"); herr != nil {
			return herr
		}

		if policy, err = s.store.RetrieveModelGovernancePolicy(ctx, id); err != nil {
			return s.ReplyStoreError(err, resource.ModelGovernancePolicy)
		}

		out = api.NewModelGovernancePolicy(policy)

		c.Negotiate(http.StatusOK, gin.Negotiate{
			Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
			Data:     out,
			HTMLName: htmlName,
			HTMLData: scene.New(c).WithResource(resource.ModelGovernancePolicy, out.Name, out.URL()).WithAPIData(out),
		})
		return nil
	}
}

// PatchModelGovernancePolicy partially updates an existing governance policy.
func (s *Server) PatchModelGovernancePolicy(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err    error
		id     ulid.ULID
		in     *api.ModelGovernancePolicyPatch
		policy *models.ModelGovernancePolicy
	)

	if id, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	in = &api.ModelGovernancePolicyPatch{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse governance policy data")
	}

	if err = in.Validate(); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate governance policy data")
	}

	if policy, err = s.store.RetrieveModelGovernancePolicy(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.ModelGovernancePolicy)
	}

	in.Patch(policy)

	if err = s.store.UpdateModelGovernancePolicy(ctx, policy); err != nil {
		return s.ReplyStoreError(err, resource.ModelGovernancePolicy)
	}

	if htmx.IsHTMXRequest(c) {
		htmx.TriggerUpdateEvent(c, resource.ModelGovernancePolicy)
		return nil
	}

	c.JSON(http.StatusOK, api.NewModelGovernancePolicy(policy))
	return nil
}

// DeleteModelGovernancePolicy deletes a governance policy by ID.
func (s *Server) DeleteModelGovernancePolicy(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err error
		id  ulid.ULID
	)

	if id, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	if err = s.store.DeleteModelGovernancePolicy(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.ModelGovernancePolicy)
	}

	if htmx.IsHTMXRequest(c) {
		htmx.TriggerDeleteEvent(c, resource.ModelGovernancePolicy)
	}

	c.Status(http.StatusNoContent)
	return nil
}

//=============================================================================
// Governance Policy HTMX Handlers
//=============================================================================

const (
	listGovernancePolicyTypesTemplate = "workspace/governance/forms/add_governance_policy.html"
)

// ListGovernancePolicyTypes returns the static policy-type select options.
func (s *Server) ListGovernancePolicyTypes() HandlerFunc {
	cached := s.CacheTemplate(
		listGovernancePolicyTypesTemplate,
		scene.New(nil).WithAPIData(api.NewPolicyTypeSelectList()),
	)

	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		if providerIDString := c.Query("provider_id"); providerIDString != "" {
			providerID, err := ulid.Parse(providerIDString)
			if err != nil {
				return api.Error(http.StatusBadRequest, err, "could not parse provider_id")
			}

			policyTypes := api.NewPolicyTypeSelectList()
			policyTypes.ProviderID = providerID
			c.HTML(http.StatusOK, listGovernancePolicyTypesTemplate, scene.New(c).WithAPIData(policyTypes))
			return nil
		}

		c.DataFromReader(http.StatusOK, cached.ContentLength(), cached.ContentType(), cached.Reader(), nil)
		return nil
	}
}

const (
	governancePolicyTypeFormTemplate = "workspace/governance/partials/governance_policy/input.html"
)

// RetrieveGovernancePolicyTypeForm returns a stand-in form partial for a policy type.
func (s *Server) RetrieveGovernancePolicyTypeForm() HandlerFunc {
	cached := make(map[enum.PolicyType]*web.CachedResponse, len(api.AvailablePolicyTypes))

	for _, policyType := range api.AvailablePolicyTypes {
		if options := api.NewPolicyFormOptions(policyType); options != nil {
			cached[policyType] = s.CacheTemplate(
				governancePolicyTypeFormTemplate,
				scene.New(nil).WithAPIData(options),
			)
		}
	}

	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		var (
			ok         bool
			err        error
			policyType enum.PolicyType
			rendered   *web.CachedResponse
		)

		if policyType, err = enum.ParsePolicyType(c.Param("type")); err != nil {
			return api.Error(http.StatusBadRequest, err, "could not parse policy type")
		}

		if rendered, ok = cached[policyType]; !ok {
			return api.Error(http.StatusNotFound, errors.ErrNotFound, "policy type not found")
		}

		c.DataFromReader(http.StatusOK, rendered.ContentLength(), rendered.ContentType(), rendered.Reader(), nil)
		return nil
	}
}

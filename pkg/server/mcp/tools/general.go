package tools

import (
	"context"

	"go.rtnl.ai/endeavor/pkg"
	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/gimlet"
	"go.rtnl.ai/gimlet/auth"
)

// Caller identifies the authenticated caller.
type Caller struct {
	ID    string `json:"id"`
	Type  string `json:"type"`
	Name  string `json:"name,omitempty"`
	Email string `json:"email,omitempty"`
}

// StatusOutput describes the server and authenticated caller.
type StatusOutput struct {
	Version            string           `json:"version"`
	Caller             Caller           `json:"caller"`
	DefaultEnvironment *api.Environment `json:"default_environment"`
}

// StatusTool registers a read-only server status operation.
func StatusTool(st *store.Store) Tool {
	return typedTool(StatusToolName, "Return server version, caller, and default environment.",
		Behavior{ReadOnly: true, Idempotent: true},
		func(ctx context.Context, _ struct{}) (*StatusOutput, error) {
			value, ok := gimlet.Get(ctx, gimlet.KeyUserClaims)
			claims, valid := value.(*auth.Claims)
			if !ok || !valid || claims == nil {
				return nil, NewToolError("authenticated caller is unavailable", nil)
			}

			// TODO: when we have an APIKey-to-User mapping use it to find the user for the StatusCaller.
			subject, id, err := claims.SubjectID()
			if err != nil || id.IsZero() {
				return nil, NewToolError("authenticated caller is invalid", err)
			}

			out := &StatusOutput{
				Version: pkg.Version(false),
				Caller: Caller{
					ID: id.String(), Type: subject.String(), Name: claims.Name, Email: claims.Email,
				},
			}
			environment, err := st.RetrieveDefaultEnvironment(ctx)
			if err != nil && !errors.Is(err, errors.ErrNotFound) && !errors.Is(err, errors.TidalErrNotFound) {
				return nil, err
			}
			if environment != nil {
				out.DefaultEnvironment = api.NewEnvironment(environment)
			}
			return out, nil
		},
		nil,
	)
}

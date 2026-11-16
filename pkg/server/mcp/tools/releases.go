package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/google/jsonschema-go/jsonschema"
	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/blobs"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/server/operations"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/ulid"
)

// ReleaseInput identifies a release by ULID.
type ReleaseInput struct {
	ReleaseID string `json:"release_id" jsonschema:"The ULID of the release."`
}

// ListReleasesInput selects releases by task or environment and pages the results.
type ListReleasesInput struct {
	Task        string `json:"task,omitempty" jsonschema:"Optional task ULID or slug to filter releases."`
	Environment string `json:"environment,omitempty" jsonschema:"Optional environment ULID or slug to filter releases."`
	PageSize    int    `json:"page_size,omitempty" jsonschema:"Maximum number of releases to return."`
	Offset      int    `json:"offset,omitempty" jsonschema:"Number of releases to skip."`
}

// CallReleaseInput calls a deployed release with text input and stored media IDs.
type CallReleaseInput struct {
	ReleaseID   string   `json:"release_id" jsonschema:"ULID of the deployed release."`
	Input       string   `json:"input,omitempty" jsonschema:"Optional text context to send to the release."`
	Attachments []string `json:"attachments,omitempty" jsonschema:"ULIDs of media uploaded outside MCP to attach to this call."`
}

// ListReleasesTool registers the API-backed release list operation.
func ListReleasesTool(st *store.Store) Tool {
	return typedTool(ListReleasesToolName, "List releases by task or environment.",
		Behavior{ReadOnly: true, Idempotent: true},
		func(ctx context.Context, in ListReleasesInput) (*api.ReleaseList, error) {
			query := &api.ReleaseListQuery{}
			query.PageSize, query.Offset = in.PageSize, in.Offset

			// Resolve transport selectors before building the store filter.
			if in.Task != "" || in.Environment != "" {
				err := st.WithReadOnly(ctx, func(tx *store.Txn) (err error) {
					if in.Task != "" {
						value := strings.TrimSpace(in.Task)
						var identifier any = value
						if id, parseErr := ulid.Parse(value); parseErr == nil {
							identifier = id
						} else if validationErr := api.ValidateIdentifier("task", in.Task); validationErr != nil {
							return NewToolError(validationErr.Error(), validationErr).
								WithOutcome(OutcomeInvalidArgs).
								WithCategory(CategoryInvalidValue)
						}
						if query.TaskID, err = tx.TaskExists(identifier); err != nil {
							return err
						}
					}
					if in.Environment != "" {
						value := strings.TrimSpace(in.Environment)
						var identifier any = value
						if id, parseErr := ulid.Parse(value); parseErr == nil {
							identifier = id
						} else if validationErr := api.ValidateIdentifier("environment", in.Environment); validationErr != nil {
							return NewToolError(validationErr.Error(), validationErr).
								WithOutcome(OutcomeInvalidArgs).
								WithCategory(CategoryInvalidValue)
						}
						if query.EnvironmentID, err = tx.EnvironmentExists(identifier); err != nil {
							return err
						}
					}
					return nil
				})
				if err != nil {
					return nil, safeOperationError("invalid list_releases arguments", err)
				}
			}

			releases, err := operations.ListReleases(ctx, st, query.Filter("-created"))
			if err != nil {
				return nil, safeOperationError("invalid list_releases arguments", err)
			}
			return &api.ReleaseList{Page: paging.NewPage(&query.PageQuery), Releases: releases}, nil
		}, nil,
	)
}

// GetReleaseTool registers the API-backed release retrieval operation.
func GetReleaseTool(st *store.Store) Tool {
	return typedTool(GetReleaseToolName, "Get a release by ULID.",
		Behavior{ReadOnly: true, Idempotent: true},
		func(ctx context.Context, in ReleaseInput) (*api.Release, error) {
			id, err := api.ParseULID("release_id", in.ReleaseID)
			if err != nil {
				return nil, safeOperationError("invalid get_release arguments", err)
			}
			out, err := operations.GetRelease(ctx, st, id)
			if err != nil {
				return nil, safeOperationError("invalid get_release arguments", err)
			}
			return out, nil
		}, nil,
	)
}

// CreateReleaseTool registers staged release creation.
func CreateReleaseTool(st *store.Store) Tool {
	return typedTool(CreateReleaseToolName, "Create a staged, non-live release.",
		Behavior{ReadOnly: false, Idempotent: false},
		func(ctx context.Context, in api.ReleaseCreate) (*api.ReleaseList, error) {
			out, err := operations.CreateRelease(ctx, st, &in, false, nil)
			return out, safeOperationError("invalid create_release arguments", err)
		}, nil,
	)
}

// DeployReleaseTool registers release deployment and route refresh.
func DeployReleaseTool(st *store.Store, refresh func(context.Context) error) Tool {
	return typedTool(DeployReleaseToolName, "Deploy a staged release.",
		Behavior{ReadOnly: false, Idempotent: false},
		func(ctx context.Context, in ReleaseInput) (*api.Release, error) {
			id, err := api.ParseULID("release_id", in.ReleaseID)
			if err != nil {
				return nil, safeOperationError("unable to deploy release", err)
			}
			out, err := operations.DeployRelease(ctx, st, id, refresh)
			if err != nil {
				return nil, safeOperationError("unable to deploy release", err)
			}
			return out, nil
		}, nil,
	)
}

// RetireReleaseTool registers release retirement and route refresh.
func RetireReleaseTool(st *store.Store, refresh func(context.Context) error) Tool {
	return typedTool(RetireReleaseToolName, "Retire a release.",
		Behavior{ReadOnly: false, Idempotent: false},
		func(ctx context.Context, in ReleaseInput) (*api.Release, error) {
			id, err := api.ParseULID("release_id", in.ReleaseID)
			if err != nil {
				return nil, safeOperationError("unable to retire release", err)
			}
			out, err := operations.RetireRelease(ctx, st, id, refresh)
			if err != nil {
				return nil, safeOperationError("unable to retire release", err)
			}
			return out, nil
		}, nil,
	)
}

// CallReleaseTool registers a deployed release call with existing media attachments.
func CallReleaseTool(st *store.Store, blobStore blobs.Store) Tool {
	tool := typedTool(CallReleaseToolName, "Call a deployed release. Input attachments must be referenced by their media ULID in the request.",
		Behavior{ReadOnly: false, Idempotent: false},
		func(ctx context.Context, in CallReleaseInput) (*api.ReleaseTestResponse, error) {
			releaseID, err := api.ParseULID("release_id", in.ReleaseID)
			if err != nil {
				return nil, safeOperationError("unable to call release", err)
			}

			attachmentIDs := make([]ulid.ULID, 0, len(in.Attachments))
			for i, value := range in.Attachments {
				id, err := api.ParseULID(fmt.Sprintf("attachments[%d]", i), value)
				if err != nil {
					return nil, safeOperationError("unable to call release", err)
				}
				attachmentIDs = append(attachmentIDs, id)
			}

			out, err := callRelease(ctx, st, blobStore, releaseID, in.Input, attachmentIDs)
			if err != nil {
				if errors.Is(err, errors.ErrNotFound) || errors.Is(err, errors.TidalErrNotFound) {
					return nil, safeOperationError("unable to call release", err)
				}
				if releaseErr, ok := errors.AsType[*operations.ReleaseError](err); ok {
					message := releaseErr.Message
					if message == "" {
						message = "unable to call release"
					}
					return nil, NewToolError(message, releaseErr)
				}
				return nil, safeOperationError("unable to call release", err)
			}
			if out.Error != "" {
				return nil, NewToolError(out.Error, nil)
			}
			return out, nil
		}, nil,
	)

	tool.InputSchema = modifyCallReleaseSchema(tool.InputSchema)
	return tool
}

// Adds the text-or-attachments constraint to the generated schema at tool
// registration. Schema encoding failures panic, so ensure this is only called
// in server init.
func modifyCallReleaseSchema(inputSchema json.RawMessage) json.RawMessage {
	var schema jsonschema.Schema
	if err := json.Unmarshal(inputSchema, &schema); err != nil {
		panic(fmt.Errorf("decode call_release input schema: %w", err))
	}

	minAttachments := 1
	schema.AnyOf = []*jsonschema.Schema{
		{
			Required: []string{"input"},
			Properties: map[string]*jsonschema.Schema{
				"input": {Type: "string", Pattern: `\S`},
			},
		},
		{
			Required: []string{"attachments"},
			Properties: map[string]*jsonschema.Schema{
				"attachments": {Type: "array", MinItems: &minAttachments},
			},
		},
	}

	encoded, err := json.Marshal(schema)
	if err != nil {
		panic(fmt.Errorf("encode call_release input schema: %w", err))
	}
	return encoded
}

// Sends context and stored media attachments to a deployed release.
func callRelease(ctx context.Context, st *store.Store, blobStore blobs.Store, releaseID ulid.ULID, input string, attachmentIDs []ulid.ULID) (*api.ReleaseTestResponse, error) {
	input = strings.TrimSpace(input)
	if input == "" && len(attachmentIDs) == 0 {
		return nil, NewToolError("input or at least one attachment is required", nil).
			WithOutcome(OutcomeInvalidArgs).
			WithCategory(CategoryInvalidValue)
	}

	// Resolve a live endpoint before opening any attachment content.
	release, err := st.RetrieveRelease(ctx, releaseID)
	if err != nil {
		return nil, &operations.ReleaseError{Resource: resource.Release, Err: err}
	}

	endpoint, err := release.Endpoint()
	if err != nil {
		return nil, fmt.Errorf("get release endpoint: %w", err)
	}
	if endpoint == "" {
		return nil, errors.New("release is not deployed")
	}
	if len(attachmentIDs) > 0 && blobStore == nil {
		return nil, errors.New("media storage is unavailable")
	}

	// Resolve media metadata now; defer blob reads to the shared multipart encoder.
	attachments := make([]operations.ReleaseCallAttachment, 0, len(attachmentIDs))
	for _, mediaID := range attachmentIDs {
		media, err := st.RetrieveMedia(ctx, mediaID)
		if err != nil {
			return nil, fmt.Errorf("retrieve media %s: %w", mediaID, err)
		}

		attachments = append(attachments, operations.ReleaseCallAttachment{
			Name:        media.Name,
			ContentType: media.ContentType.String(),
			Open: func(ctx context.Context) (io.ReadCloser, error) {
				return blobStore.Get(ctx, media.URI)
			},
		})
	}

	return operations.CallReleaseEndpoint(ctx, endpoint, input, attachments)
}

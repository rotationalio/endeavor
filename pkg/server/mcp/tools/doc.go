// Package tools defines SDK-neutral MCP tools backed by API types and shared
// application operations.
//
// # Adding a tool
//
// Put tools in resource files such as agents.go and cross-resource tools such as
// status in general.go. Define each input and output near the tool. Use
// [typedTool] for ordinary typed handlers; it infers the input schema, strictly
// decodes one JSON object, calls the handler, and encodes its result. Set
// [Behavior] explicitly. Return the API response DTO unless the tool needs an
// intentional MCP-only projection.
//
// A tool can delegate directly to a shared operation:
//
//	func CreateAgentTool(st *store.Store) Tool {
//	    return typedTool(CreateAgentToolName, "Create an agent.",
//	        Behavior{ReadOnly: false, Destructive: false, Idempotent: false},
//	        func(ctx context.Context, in api.AgentCreate) (*api.Agent, error) {
//	            return operations.Agent.Create(ctx, st, in)
//	        },
//	    )
//	}
//
// Use a small adapter when MCP input adds a path identifier or returns a
// compact projection. Keep that adaptation in the resource file; do not repeat
// validation or persistence there.
//
// Retrieve and list are separate tools: get_* takes an identifier and returns
// one resource DTO, while list_* takes filters and paging and returns a
// collection envelope. Do not combine them behind an optional identifier.
//
// # Deprecation of the list identifier parameter
//
// list_agents, list_tasks, and list_test_cases previously accepted an optional
// identifier that returned a one-element list. That parameter was removed
// without a deprecation period, because inputs are decoded strictly and a
// silently ignored identifier would return an unrelated list. Callers sending
// it now receive an invalid-arguments error and must switch to get_agent,
// get_task, or get_test_case.
//
// # Adding a resource
//
// Define writable API request types beside the response DTO in `pkg/api/v2`.
// For example, [api.AgentCreate.API] converts a create request, while
// [api.AgentUpdate.Patch] and [api.AgentUpdate.Put] apply shallow field
// replacements. Bind [api.AgentUpdate] in both HTTP methods and choose the
// matching conversion for PATCH or PUT.
//
// Put shared create, patch, put, list, retrieve, and delete behavior in a
// stateless resource value under `pkg/server/operations`. Both HTTP handlers and
// MCP tools call the same methods with the request context and store. Request
// types keep validation and conversion consistent; operations own lookup,
// authorization, persistence, and shared side effects. List accepts a
// `filter.ListFilter`; each transport builds its own filters and paging.
//
// For agents, the shared API can look like this:
//
//	var Agent agentOps
//
//	func (agentOps) Create(ctx context.Context, st *store.Store,
//	    in api.AgentCreate) (*api.Agent, error) { /* validate and persist */ }
//
//	func (agentOps) Patch(ctx context.Context, st *store.Store,
//	    ulidOrSlug string, in api.AgentUpdate) (*api.Agent, error) { /* load, apply, persist */ }
//
//	func (agentOps) List(ctx context.Context, st *store.Store,
//	    filters filter.ListFilter) ([]*api.Agent, error) { /* query and convert */ }
//
// Add [Tool] values to a [Registry] for the server endpoint that should expose
// them. Use [ToolError] only for errors safe to show directly to an MCP client.
// Application errors remain transport-neutral until the MCP boundary maps them.
//
// # Generic API tools
//
// [APITools] exposes an existing filtered [Registry] through [ToolCallToolName]
// and [ToolHelpToolName]. The dispatcher invokes the selected tool's handler
// with the caller context; help uses the same definitions for its index and
// detailed input schema. Build the registry with the server's policy applied so
// excluded or disallowed tools cannot be discovered or called.
package tools

package gyro

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	"strings"
	"unicode"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/mcp"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/horizon/capabilities"
	"go.rtnl.ai/horizon/schema"
	"go.rtnl.ai/x/mime"
)

// capabilityBinding pairs a Horizon definition with its execution function.
type capabilityBinding struct {
	definition capabilities.Definition
	execute    func(context.Context, capabilities.Request) (capabilities.Response, *capabilities.Error)
}

// capabilitySet contains the capabilities bound to one runner.
type capabilitySet struct {
	names    []capabilities.Name
	bindings map[capabilities.Name]capabilityBinding
}

// lookup returns the binding for an exact capability name.
func (s *capabilitySet) lookup(name capabilities.Name) (capabilityBinding, error) {
	if s == nil {
		return capabilityBinding{}, capabilities.ErrNotFound
	}
	binding, ok := s.bindings[name]
	if !ok {
		return capabilityBinding{}, fmt.Errorf("%w: %s", capabilities.ErrNotFound, name)
	}
	return binding, nil
}

// add inserts one binding and rejects duplicate names.
func (s *capabilitySet) add(binding capabilityBinding) error {
	if s == nil {
		return errors.New("capability set is required")
	}
	if err := binding.definition.Name.Validate(); err != nil {
		return err
	}
	if s.bindings == nil {
		s.bindings = make(map[capabilities.Name]capabilityBinding)
	}
	if _, ok := s.bindings[binding.definition.Name]; ok {
		return fmt.Errorf("duplicate capability name %q", binding.definition.Name)
	}
	s.names = append(s.names, binding.definition.Name)
	s.bindings[binding.definition.Name] = binding
	return nil
}

// LookupCapabilities returns requested definitions bound to this runner.
func (r *Runner) LookupCapabilities(_ context.Context, names []capabilities.Name) ([]capabilities.Definition, error) {
	definitions := make([]capabilities.Definition, 0, len(names))
	for _, name := range names {
		binding, err := r.capabilities.lookup(name)
		if err != nil {
			return nil, err
		}
		definitions = append(definitions, binding.definition.Clone())
	}
	return definitions, nil
}

// ExecuteCapability dispatches one request to a bound capability.
func (r *Runner) ExecuteCapability(ctx context.Context, request capabilities.Request) (capabilities.Response, *capabilities.Error) {
	ctx, _, spanEnd := teltrace.StartSpan(ctx, tracer, "gyro.capability.execute",
		trace.WithAttributes(attribute.String("capability.name", string(request.Name))),
	)

	binding, err := r.capabilities.lookup(request.Name)
	if err != nil {
		teltrace.AddSpanEvent(ctx, "gyro.capability.lookup.failed")
		spanEnd("capability lookup failed", err)
		return capabilities.Response{}, capabilityError(err)
	}

	response, capabilityErr := binding.execute(ctx, request)
	if capabilityErr != nil {
		teltrace.AddSpanEvent(ctx, "gyro.capability.execution.failed")
		spanEnd("capability execution failed", capabilityErr)
		return capabilities.Response{}, capabilityErr
	}
	spanEnd("capability executed", nil)
	return response, nil
}

// newMCPBindings creates private capability bindings from an MCP tool set.
func newMCPBindings(set mcp.ToolSet) (*capabilitySet, error) {
	if set == nil {
		return nil, errors.New("MCP tool set is required")
	}

	bindings := &capabilitySet{
		bindings: make(map[capabilities.Name]capabilityBinding),
	}
	namespaces := make(map[string]mcp.ServerID)

	for _, tool := range set.Definitions() {
		name, err := capabilityName(tool.ServerName, tool.Name)
		if err != nil {
			return nil, fmt.Errorf("MCP tool %s: %w", tool.ID, err)
		}
		serverID, ok := set.ServerID(tool.ID)
		if !ok || serverID.IsZero() {
			return nil, fmt.Errorf("MCP tool %s has no selected server", tool.ID)
		}
		namespace, _ := normalizeCapabilityLabel(tool.ServerName)
		if previous, ok := namespaces[namespace]; ok && previous != serverID {
			return nil, fmt.Errorf("MCP servers %s and %s have the same namespace %q", previous, serverID, namespace)
		}
		namespaces[namespace] = serverID

		definition, err := capabilityDefinition(tool, name)
		if err != nil {
			return nil, fmt.Errorf("convert MCP tool %s: %w", tool.ID, err)
		}
		if tool.ID.IsZero() {
			return nil, errors.New("MCP tool ID is required")
		}

		toolID := tool.ID
		binding := capabilityBinding{
			definition: definition,
			execute: func(ctx context.Context, request capabilities.Request) (capabilities.Response, *capabilities.Error) {
				arguments := request.Arguments
				if arguments == nil {
					arguments = map[string]any{}
				}
				args, err := json.Marshal(arguments)
				if err != nil {
					return capabilities.Response{}, capabilityError(fmt.Errorf("encode MCP tool arguments: %w", err))
				}

				result, err := set.ExecuteTool(ctx, toolID, args)
				if err != nil {
					return capabilities.Response{}, capabilityError(err)
				}

				response, err := capabilityResponse(result)
				if err != nil {
					return capabilities.Response{}, capabilityError(err)
				}
				return response, nil
			},
		}
		if err := bindings.add(binding); err != nil {
			return nil, err
		}
	}

	return bindings, nil
}

// capabilityName combines normalized server and tool labels.
func capabilityName(serverName, toolName string) (capabilities.Name, error) {
	server, serverErr := normalizeCapabilityLabel(serverName)
	tool, toolErr := normalizeCapabilityLabel(toolName)
	if serverErr != nil || toolErr != nil {
		return "", errors.Join(serverErr, toolErr)
	}

	name := capabilities.Name(server + "__" + tool)
	if err := name.Validate(); err != nil {
		return "", err
	}
	return name, nil
}

// normalizeCapabilityLabel removes unsupported characters and normalizes whitespace.
func normalizeCapabilityLabel(label string) (string, error) {
	var normalized strings.Builder
	for _, char := range label {
		switch {
		case unicode.IsSpace(char):
			normalized.WriteByte(' ')
		case char >= 'A' && char <= 'Z':
			normalized.WriteRune(char + ('a' - 'A'))
		case char >= 'a' && char <= 'z', char >= '0' && char <= '9', char == '_', char == '-':
			normalized.WriteRune(char)
		}
	}
	value := strings.Join(strings.Fields(normalized.String()), "_")
	if value == "" {
		return "", errors.New("capability label is empty after normalization")
	}
	return value, nil
}

// capabilityDefinition converts a tool definition to a Horizon definition.
func capabilityDefinition(tool mcp.Tool, name capabilities.Name) (capabilities.Definition, error) {
	var object map[string]any
	if err := json.Unmarshal(tool.InputSchema, &object); err != nil {
		return capabilities.Definition{}, fmt.Errorf("decode input schema: %w", err)
	}
	if object == nil {
		return capabilities.Definition{}, errors.New("input schema must be a JSON object")
	}

	return capabilities.Definition{
		Name:        name,
		Description: tool.Description,
		InputSchema: &schema.Schema{
			MimeType: mime.ApplicationSchemaJSON,
			Data:     string(append(json.RawMessage(nil), tool.InputSchema...)),
		},
	}, nil
}

// capabilityResponse converts supported MCP results to Horizon text content.
func capabilityResponse(result mcp.ToolResult) (capabilities.Response, error) {
	text := strings.Join(result.Text, "\n\n")
	if len(result.StructuredContent) == 0 {
		return capabilities.NewToolTextContentResponse(text), nil
	}

	var compact bytes.Buffer
	if err := json.Compact(&compact, result.StructuredContent); err != nil {
		return capabilities.Response{}, fmt.Errorf("invalid MCP structured result: %w", err)
	}
	structured := compact.String()
	if text == "" {
		return capabilities.NewToolTextContentResponse(structured), nil
	}
	return capabilities.NewToolTextContentResponse(text + "\n\nStructured content (JSON):\n" + structured), nil
}

// capabilityError maps execution failures to model-safe Horizon errors.
func capabilityError(err error) *capabilities.Error {
	if err == nil {
		return nil
	}

	var toolErr *mcp.ToolError
	if errors.As(err, &toolErr) && toolErr.Correctable {
		message := toolErr.Message
		if message == "" {
			message = "The MCP tool could not complete this request. Check the arguments before trying again."
		}
		return &capabilities.Error{Retryable: true, Message: message, Cause: err}
	}

	return &capabilities.Error{
		Message: "MCP tool execution failed.",
		Cause:   err,
	}
}

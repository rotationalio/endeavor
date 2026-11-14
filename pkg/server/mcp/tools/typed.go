package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
)

// TypedHandler handles a decoded tool input and returns a typed result.
type TypedHandler[Input, Output any] func(context.Context, Input) (Output, error)

// typedTool builds a tool schema and adapts a typed handler to the neutral
// JSON handler used by the MCP SDK boundary.
func typedTool[Input, Output any](name Name, description string, behavior Behavior, handle TypedHandler[Input, Output], after PostHook) Tool {
	return Tool{
		Name:        name,
		Description: description,
		InputSchema: inferInputSchemaOrPanic[Input](),
		Behavior:    behavior,
		Handler: func(ctx context.Context, raw json.RawMessage) (json.RawMessage, error) {
			in, err := decodeInput[Input](raw)
			if err != nil {
				return nil, err
			}
			out, err := handle(ctx, in)
			if err != nil {
				return nil, err
			}
			return json.Marshal(out)
		},
		After: after,
	}
}

// decodeInput decodes a JSON raw message into a typed value.
func decodeInput[T any](raw json.RawMessage) (T, error) {
	var out T
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || raw[0] != '{' {
		return out, NewToolError("arguments must be a JSON object", nil)
	}

	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&out); err != nil {
		field := inputErrorField[T](raw)
		if field == "" {
			return out, NewToolError("invalid tool arguments", err)
		}
		return out, NewToolError("invalid tool arguments: check field "+field, err).WithField(field)
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return out, NewToolError("arguments must contain one JSON object", err)
	}
	return out, nil
}

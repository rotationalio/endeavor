package tools

import (
	"bytes"
	"context"
	"encoding"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strconv"
	"strings"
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

// Strictly decodes one object and returns safe field-aware input errors.
func decodeInput[T any](raw json.RawMessage) (T, error) {
	var out T
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || raw[0] != '{' {
		return out, NewToolError("arguments must be a JSON object", nil).
			WithOutcome(OutcomeInvalidArgs).
			WithCategory(CategoryInvalidValue).WithField("")
	}

	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&out); err != nil {
		if field, ok := unknownField(err); ok {
			message := fmt.Sprintf("invalid tool arguments: unknown field %q", field)
			return out, NewToolError(message, err).
				WithOutcome(OutcomeInvalidArgs).
				WithCategory(CategoryUnknownField).WithField(field)
		}

		field := inputErrorField[T](raw)
		if typeError, ok := errors.AsType[*json.UnmarshalTypeError](err); ok {
			if field == "" {
				return out, NewToolError("invalid tool arguments", err).
					WithOutcome(OutcomeInvalidArgs).
					WithCategory(CategoryWrongType).WithField("")
			}
			message := fmt.Sprintf("invalid tool arguments: field %s must be %s", field, jsonTypeName(typeError.Type))
			return out, NewToolError(message, err).
				WithOutcome(OutcomeInvalidArgs).
				WithCategory(CategoryWrongType).WithField(field)
		}
		if field != "" {
			message := fmt.Sprintf("invalid tool arguments: field %s has an invalid value", field)
			return out, NewToolError(message, err).
				WithOutcome(OutcomeInvalidArgs).
				WithCategory(CategoryInvalidValue).WithField(field)
		}
		return out, NewToolError("invalid tool arguments", err).
			WithOutcome(OutcomeInvalidArgs).
			WithCategory(CategoryInvalidValue).WithField("")
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return out, NewToolError("arguments must contain one JSON object", err).
			WithOutcome(OutcomeInvalidArgs).
			WithCategory(CategoryInvalidValue).WithField("")
	}
	return out, nil
}

// unknownField extracts the field name reported by encoding/json's strict decoder.
func unknownField(err error) (string, bool) {
	const prefix = "json: unknown field "
	message := err.Error()
	if !strings.HasPrefix(message, prefix) {
		return "", false
	}
	field, unquoteErr := strconv.Unquote(strings.TrimPrefix(message, prefix))
	return field, unquoteErr == nil
}

// jsonTypeName returns the JSON type expected by a Go field.
func jsonTypeName(t reflect.Type) string {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	textUnmarshaler := reflect.TypeFor[encoding.TextUnmarshaler]()
	if t.Implements(textUnmarshaler) || reflect.PointerTo(t).Implements(textUnmarshaler) {
		return "a string"
	}
	switch t.Kind() {
	case reflect.String:
		return "a string"
	case reflect.Bool:
		return "a boolean"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return "a number"
	case reflect.Struct, reflect.Map:
		return "an object"
	case reflect.Array, reflect.Slice:
		return "an array"
	default:
		return "a valid value"
	}
}

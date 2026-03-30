package tracing

import (
	"fmt"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.rtnl.ai/ulid"
)

// EndeavorAttributeNamespace is the key prefix for custom endeavor.* trace attributes.
const EndeavorAttributeNamespace = "endeavor."

// -----------------------------------------------------------------------------
// endeavor.* namespaced attributes
// -----------------------------------------------------------------------------

// EndeavorKey returns a namespaced attribute key (suffix is e.g. "task.id").
func EndeavorKey(suffix string) attribute.Key {
	return attribute.Key(EndeavorAttributeNamespace + suffix)
}

// EndeavorAny returns a string attribute for v under [EndeavorAttributeNamespace].
func EndeavorAny(suffix string, v any) attribute.KeyValue {
	return attribute.String(EndeavorAttributeNamespace+suffix, fmt.Sprintf("%v", v))
}

// EndeavorString returns a string attribute under [EndeavorAttributeNamespace].
func EndeavorString(suffix, value string) attribute.KeyValue {
	return attribute.String(EndeavorAttributeNamespace+suffix, value)
}

// EndeavorStringer returns an attribute for v.String() under [EndeavorAttributeNamespace].
func EndeavorStringer(suffix string, v fmt.Stringer) attribute.KeyValue {
	return attribute.Stringer(EndeavorAttributeNamespace+suffix, v)
}

// EndeavorInt returns an int attribute under [EndeavorAttributeNamespace].
func EndeavorInt(suffix string, v int) attribute.KeyValue {
	return attribute.Int(EndeavorAttributeNamespace+suffix, v)
}

// EndeavorInt64 returns an int64 attribute under [EndeavorAttributeNamespace].
func EndeavorInt64(suffix string, v int64) attribute.KeyValue {
	return attribute.Int64(EndeavorAttributeNamespace+suffix, v)
}

// EndeavorFloat64 returns a float64 attribute under [EndeavorAttributeNamespace].
func EndeavorFloat64(suffix string, v float64) attribute.KeyValue {
	return attribute.Float64(EndeavorAttributeNamespace+suffix, v)
}

// EndeavorBool returns a bool attribute under [EndeavorAttributeNamespace].
func EndeavorBool(suffix string, v bool) attribute.KeyValue {
	return attribute.Bool(EndeavorAttributeNamespace+suffix, v)
}

// EndeavorTime returns a time attribute under [EndeavorAttributeNamespace].
func EndeavorTime(suffix string, v time.Time) attribute.KeyValue {
	return attribute.String(EndeavorAttributeNamespace+suffix, v.Format(time.RFC3339))
}

// EndeavorDuration returns a duration attribute under [EndeavorAttributeNamespace].
func EndeavorDuration(suffix string, v time.Duration) attribute.KeyValue {
	return attribute.String(EndeavorAttributeNamespace+suffix, v.String())
}

// -----------------------------------------------------------------------------
// Composite helpers
// -----------------------------------------------------------------------------

// UlidAttrs returns a single endeavor.<field> string attribute when id is non-zero.
// field is the suffix after the endeavor namespace, e.g. "agent.id" or "integration.id".
func UlidAttrs(field string, id ulid.ULID) []attribute.KeyValue {
	if id.IsZero() {
		return nil
	}
	return []attribute.KeyValue{EndeavorKey(field).String(id.String())}
}

// IdentifierAttrs encodes a polymorphic retrieve/exists key as endeavor.identifier.kind
// and endeavor.identifier.value. Accepts ulid.ULID ("ulid"), non-empty string ("slug"),
// or yields kind "invalid" for other types or zero ULID / empty string.
func IdentifierAttrs(id any) []attribute.KeyValue {
	switch v := id.(type) {
	case ulid.ULID:
		if v.IsZero() {
			return nil
		}
		return []attribute.KeyValue{
			EndeavorKey("identifier.kind").String("ulid"),
			EndeavorKey("identifier.value").String(v.String()),
		}
	case string:
		if v == "" {
			return nil
		}
		return []attribute.KeyValue{
			EndeavorKey("identifier.kind").String("slug"),
			EndeavorKey("identifier.value").String(v),
		}
	default:
		return []attribute.KeyValue{EndeavorKey("identifier.kind").String("invalid")}
	}
}

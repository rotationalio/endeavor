package attrs

import (
	"fmt"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.rtnl.ai/endeavor/pkg/storev2/resource"
	"go.rtnl.ai/ulid"
)

// A key prefix for custom endeavor.* trace attributes.
const Namespace = "endeavor."

// Returns the attribute key for the given suffix.
func Key(suffix string) attribute.Key {
	return attribute.Key(Namespace + suffix)
}

// Returns the verbosely formatted string value of a value.
func Any(suffix string, value any) attribute.KeyValue {
	return attribute.String(Namespace+suffix, fmt.Sprintf("%v", value))
}

// Returns the string attribute.
func String(suffix, value string) attribute.KeyValue {
	return attribute.String(Namespace+suffix, value)
}

// Returns the stringer attribute (e.g. with a String() method)
func Stringer(suffix string, value fmt.Stringer) attribute.KeyValue {
	return attribute.Stringer(Namespace+suffix, value)
}

// Returns the int attribute.
func Int(suffix string, value int) attribute.KeyValue {
	return attribute.Int(Namespace+suffix, value)
}

// Returns the int64 attribute.
func Int64(suffix string, value int64) attribute.KeyValue {
	return attribute.Int64(Namespace+suffix, value)
}

// Returns the float64 attribute.
func Float64(suffix string, value float64) attribute.KeyValue {
	return attribute.Float64(Namespace+suffix, value)
}

// Returns the boolean attribute.
func Bool(suffix string, value bool) attribute.KeyValue {
	return attribute.Bool(Namespace+suffix, value)
}

// Returns the time attribute formatted as a string in RFC3339 format.
func Time(suffix string, value time.Time) attribute.KeyValue {
	return attribute.String(Namespace+suffix, value.Format(time.RFC3339))
}

// Returns the duration attribute formatted as a string.
func Duration(suffix string, value time.Duration) attribute.KeyValue {
	return attribute.String(Namespace+suffix, value.String())
}

// Records the identifier as a ULID for the resource. E.g. endeavor.task.ulid.1234567890.
// If the ULID is zero, it encodes as "endeavor.task.ulid.invalid".
func ULID(resource resource.Resource, id ulid.ULID) attribute.KeyValue {
	if id.IsZero() {
		return Bool(resource.String()+".ulid.invalid", true)
	}
	return String(resource.String()+".ulid", id.String())
}

// Records the identifier as a slug for the resource. E.g. endeavor.agent.slug.
// If the slug is empty, it encodes as "endeavor.agent.slug.invalid".
func Slug(resource resource.Resource, slug string) attribute.KeyValue {
	if slug == "" {
		return Bool(resource.String()+".slug.invalid", true)
	}
	return String(resource.String()+".slug", slug)
}

// Encodes a ULID or a slug as an endeavor identifier based on the resource. For
// example, a task with ID "1234567890" and resource "task" would encode as
// "endeavor.task.ulid.1234567890". Accepts a non-zero ULID or a non-empty slug. If the
// value is zero ULID or empty string, it encodes as "endeavor.task.identifier.invalid".
func Identifier(resource resource.Resource, id any) attribute.KeyValue {
	switch value := id.(type) {
	case ulid.ULID:
		return ULID(resource, value)
	case string:
		return Slug(resource, value)
	default:
		return Bool(resource.String()+".identifier.invalid", true)
	}
}

// GenericFK encodes a compound foreign key that has an ID and a type (kind) so that
// they can be linked to any other table (and are indexed together); e.g. comments have
// an  object_id and object_type field so they can be linked with either a generation or
// an experiment depending on what is being commented on. The resource is the
// originating object, e.g. "object", the id is the ID of the object, and the kind is
// the type of the object, e.g. "generation" or "experiment".
func GenericFK(resource resource.Resource, id ulid.ULID, kind string) []attribute.KeyValue {
	return []attribute.KeyValue{
		ULID(resource, id),
		String(resource.String()+".type", kind),
	}
}

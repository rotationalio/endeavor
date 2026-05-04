package postgres

import (
	"go.opentelemetry.io/otel/attribute"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
)

// concatAttrs flattens multiple attribute slices into one, in order. Nil or empty slices contribute nothing.
func concatAttrs(parts ...[]attribute.KeyValue) []attribute.KeyValue {
	var out []attribute.KeyValue
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

// titlePrefixMaxRunes limits trace attribute size for arbitrary titles (e.g. slugify).
const titlePrefixMaxRunes = 96

// truncateRunes returns s truncated to at most max runes, or empty if max <= 0 or s is empty.
func truncateRunes(s string, max int) string {
	if max <= 0 || s == "" {
		return ""
	}
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max])
}

// titlePrefixAttr returns endeavor.title.prefix with the title truncated to [titlePrefixMaxRunes] runes.
func titlePrefixAttr(title string) attribute.KeyValue {
	return teltrace.EndeavorKey("title.prefix").String(truncateRunes(title, titlePrefixMaxRunes))
}

// slugResultAttr returns endeavor.slug for a lookup-by-slug outcome or input slug.
func slugResultAttr(slug string) attribute.KeyValue {
	return teltrace.EndeavorKey("slug").String(slug)
}

// enumStringAttr returns endeavor.<field> with v's String() value for enums and similar types.
// field is the suffix, e.g. "run.status" or "metric.type".
func enumStringAttr(field string, v interface{ String() string }) attribute.KeyValue {
	return teltrace.EndeavorKey(field).String(v.String())
}

// contentTypeAttr returns endeavor.object_type for a content-type enum value.
func contentTypeAttr(ct enum.ContentType) attribute.KeyValue {
	return teltrace.EndeavorKey("object_type").String(ct.String())
}

// ulidCursorAttrs returns endeavor.page.* pagination attributes for a ULID cursor
// (size, optional start/end). Returns nil if page is nil.
func ulidCursorAttrs(page *models.ULIDCursor) []attribute.KeyValue {
	if page == nil {
		return nil
	}
	out := []attribute.KeyValue{
		teltrace.EndeavorKey("page.size").Int64(int64(page.PageSize())),
	}
	if !page.StartIndex.IsZero() {
		out = append(out, teltrace.EndeavorKey("page.start").String(page.StartIndex.String()))
	}
	if !page.EndIndex.IsZero() {
		out = append(out, teltrace.EndeavorKey("page.end").String(page.EndIndex.String()))
	}
	return out
}

// reviewCursorAttrs returns optional list filters for review queries: filter.experiment_id
// and filter.user_id when the corresponding cursor fields are non-zero. Returns nil if page is nil.
func reviewCursorAttrs(page *models.ReviewCursor) []attribute.KeyValue {
	if page == nil {
		return nil
	}
	var out []attribute.KeyValue
	if !page.ExperimentID.IsZero() {
		out = append(out, teltrace.EndeavorKey("filter.experiment_id").String(page.ExperimentID.String()))
	}
	if !page.UserID.IsZero() {
		out = append(out, teltrace.EndeavorKey("filter.user_id").String(page.UserID.String()))
	}
	return out
}

// mediaCursorAttrs returns media list filter attributes (content type, created_by) plus
// [ulidCursorAttrs] for the embedded ULID cursor. Returns nil if cursor is nil.
func mediaCursorAttrs(cursor *models.MediaCursor) []attribute.KeyValue {
	if cursor == nil {
		return nil
	}
	var out []attribute.KeyValue
	if cursor.ContentType != nil {
		out = append(out, teltrace.EndeavorKey("filter.content_type").String(*cursor.ContentType))
	}
	if cursor.CreatedBy != nil {
		out = append(out, teltrace.EndeavorKey("filter.created_by").String(cursor.CreatedBy.String()))
	}
	out = append(out, ulidCursorAttrs(&cursor.ULIDCursor)...)
	return out
}

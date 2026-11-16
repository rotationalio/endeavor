package paging

// Implements shared pagination and list-filter helpers for APIv2 endpoints.

import "go.rtnl.ai/tidal/filter"

const (
	// DefaultPageSize is applied when a list request omits page_size.
	DefaultPageSize = 25
	// MaxPageSize clamps client-supplied page_size values.
	MaxPageSize = 1000
)

// PageQuery describes standard list query parameters for APIv2 routes.
type PageQuery struct {
	PageSize int      `json:"page_size,omitempty" form:"page_size" jsonschema:"Maximum number of results to return."`
	Offset   int      `json:"offset,omitempty" form:"offset" jsonschema:"Number of results to skip."`
	OrderBy  []string `json:"order_by,omitempty" form:"order_by" jsonschema:"Field names to order by; prefix a field with '-' for descending order."`
}

// Page describes the pagination metadata returned with list responses.
type Page struct {
	PageSize int `json:"page_size,omitempty"`
	Offset   int `json:"offset,omitempty"`
}

// Normalize applies defaults and bounds to query pagination fields.
func (q *PageQuery) Normalize() {
	if q.PageSize <= 0 {
		q.PageSize = DefaultPageSize
	}
	if q.PageSize > MaxPageSize {
		q.PageSize = MaxPageSize
	}
	if q.Offset < 0 {
		q.Offset = 0
	}
}

func (q *PageQuery) Validate() (err error) {
	q.Normalize()
	return err
}

// Filter converts the page query into a tidal list filter.
func (q *PageQuery) Filter(defaultOrder ...string) *filter.Filter {
	f := &filter.Filter{}

	if q != nil {
		q.Normalize()
		f.Limit(q.PageSize).Offset(q.Offset)
		if len(q.OrderBy) > 0 {
			f.OrderBy(q.OrderBy...)
			return f
		}
	} else {
		f.Limit(DefaultPageSize).Offset(0)
	}

	if len(defaultOrder) > 0 {
		f.OrderBy(defaultOrder...)
	}
	return f
}

// NewPage returns reply metadata for a normalized list query.
func NewPage(q *PageQuery) *Page {
	if q == nil {
		return &Page{
			PageSize: DefaultPageSize,
			Offset:   0,
		}
	}

	q.Normalize()
	return &Page{
		PageSize: q.PageSize,
		Offset:   q.Offset,
	}
}

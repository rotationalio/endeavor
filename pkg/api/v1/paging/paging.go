package paging

import (
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/ulid"
)

// The paging package defines the shared pagination types used for the API.
// This package has been created to prevent circular imports between the API package and any subpackages.

// PageQuery is used for paginated queries.
type PageQuery struct {
	PageSize      int    `json:"page_size,omitempty" url:"page_size,omitempty" form:"page_size"`
	NextPageToken string `json:"next_page_token,omitempty" url:"next_page_token,omitempty" form:"next_page_token"`
}

type Page struct {
	PrevPageToken string `json:"prev_page_token,omitempty"`
	NextPageToken string `json:"next_page_token,omitempty"`
	PageSize      int    `json:"page_size,omitempty"`
}

func NewPage(page models.Page, pageSize int) (out *Page, err error) {
	out = &Page{
		PageSize: pageSize,
	}

	if page.PrevPage != nil {
		if out.PrevPageToken, err = page.PrevPage.Token(); err != nil {
			return nil, err
		}
	}

	if page.NextPage != nil {
		if out.NextPageToken, err = page.NextPage.Token(); err != nil {
			return nil, err
		}
	}

	return out, nil
}

func (q *PageQuery) Cursor() (cursor *models.ULIDCursor, err error) {
	if q.NextPageToken != "" {
		return models.ParseULIDCursor(q.NextPageToken)
	}

	return models.NewULIDCursor(ulid.Null, ulid.Null, uint32(q.PageSize)), nil
}

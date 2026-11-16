package operations

import (
	"context"
	"fmt"

	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal/filter"
)

// ListMedia lists media from the database.
func ListMedia(ctx context.Context, st *store.Store, in *api.MediaListQuery) (out *api.MediaList, err error) {
	var (
		media []*models.Media
		query *filter.Filter
	)

	if in == nil {
		in = &api.MediaListQuery{}
	}

	query = in.Filter("-created")
	if in.ContentType != "" {
		query.And("content_type", filter.Eq, in.ContentType)
	}
	// Filter media by modality bitmask. Modalities are stored as bit flags, so
	// multiple values can be combined in one query (e.g. image|audio).
	// (modality & mask) != 0 matches rows that include any of the requested bits.
	if !in.Modality.IsZero() {
		query.And(fmt.Sprintf("modality %s %d", filter.BitAnd, in.Modality), filter.Ne, 0)
	}
	if !in.CreatedBy.IsZero() {
		query.And("created_by", filter.Eq, in.CreatedBy)
	}

	if media, err = st.ListMedia(ctx, query); err != nil {
		return nil, err
	}

	return api.NewMediaList(media, &in.PageQuery), nil
}

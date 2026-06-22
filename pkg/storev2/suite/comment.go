package suite

import (
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/ulid"
)

// NewComment returns a comment row for conformance tests.
func NewComment() *models.Comment {
	return &models.Comment{
		ObjectID:   ulid.MakeSecure(),
		ObjectType: enum.ContentTypeExperiment,
		UserID:     UserAID,
		Content:    "test",
	}
}

// UpdateComment mutates a comment row for update roundtrip tests.
func UpdateComment(c *models.Comment) {
	c.Content = "test2"
}

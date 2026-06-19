package models_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/enum"
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	tsuite "go.rtnl.ai/tidal/suite"
	"go.rtnl.ai/ulid"
)

// TestCommentCRUDConformance verifies Comment satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestCommentCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*Comment]{
		Table: "comments",
		Create: func() *Comment {
			key := ulid.MakeSecure()
			email := fmt.Sprintf("comment+%s@example.com", key.String())
			user := s.insertUser("Test User", email)

			return &Comment{
				ObjectID:   ulid.MakeSecure(),
				ObjectType: enum.ContentTypeExperiment,
				UserID:     user.ID,
				Content:    "test",
			}
		},
		Update: func(c *Comment) {
			c.Content = "test2"
		},
		Phases: []tsuite.CRUDPhase{tsuite.CRUDShape, tsuite.CRUDScan, tsuite.CRUDRoundTrip},
	})
}

func TestComment_Prepare(t *testing.T) {
	t.Run("Create", func(t *testing.T) {
		objectID := ulid.MakeSecure()
		userID := ulid.MakeSecure()
		comment := &Comment{
			ObjectID:   objectID,
			ObjectType: enum.ContentTypeExperiment,
			UserID:     userID,
			Content:    "test",
		}
		comment.Prepare(tidal.Create)
		assertBaseModelPrepared(t, &comment.BaseModel, tidal.Create)
		require.Equal(t, objectID, comment.ObjectID)
		require.Equal(t, enum.ContentTypeExperiment, comment.ObjectType)
		require.Equal(t, userID, comment.UserID)
		require.Equal(t, "test", comment.Content)
	})
	t.Run("Update", func(t *testing.T) {
		comment := &Comment{
			BaseModel: mvBase,
			Content:   "test2",
		}
		comment.Prepare(tidal.Update)
		assertBaseModelPrepared(t, &comment.BaseModel, tidal.Update)
		require.Equal(t, "test2", comment.Content)
	})
}

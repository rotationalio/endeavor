package models_test

import (
	"testing"

	"go.rtnl.ai/endeavor/pkg/storev2/suite"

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
		Table:  "comments",
		Create: suite.NewComment,
		Update: suite.UpdateComment,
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
		suite.AssertBaseModelPrepared(t, &comment.BaseModel, tidal.Create)
		require.Equal(t, objectID, comment.ObjectID)
		require.Equal(t, enum.ContentTypeExperiment, comment.ObjectType)
		require.Equal(t, userID, comment.UserID)
		require.Equal(t, "test", comment.Content)
	})
	t.Run("Update", func(t *testing.T) {
		comment := &Comment{
			BaseModel: suite.MockBase,
			Content:   "test2",
		}
		comment.Prepare(tidal.Update)
		suite.AssertBaseModelPrepared(t, &comment.BaseModel, tidal.Update)
		require.Equal(t, "test2", comment.Content)
	})
}

package server

import (
	"time"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/txn"
	"go.rtnl.ai/gimlet/auth"
	"go.rtnl.ai/ulid"
)

// Retrieve the cached user record from the store from the subject info, or create the
// cached record if it does not exist.
func (s *Server) getOrCreateUser(c *gin.Context, tx txn.Txn) (user *models.User, err error) {
	var id ulid.ULID
	if id, err = s.subjectFor(c, auth.SubjectUser); err != nil {
		return nil, err
	}

	var claims *auth.Claims
	if claims, err = auth.GetClaims(c); err != nil {
		return nil, err
	}

	// Try to retrieve the user from the store
	if user, err = tx.RetrieveUser(id); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			// Create a new user record
			user = &models.User{
				BaseModel: models.BaseModel{
					ID: id,
				},
				Name:   claims.Name,
				Email:  claims.Email,
				Avatar: claims.Gravatar,
				Cached: time.Now(),
			}
			if err = tx.CreateUser(user); err != nil {
				return nil, err
			}

			return user, nil
		}

		return nil, err
	}

	return user, nil
}

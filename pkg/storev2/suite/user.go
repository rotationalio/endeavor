package suite

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal/fields"
)

// NewUser returns a user row for conformance tests.
func NewUser() *models.User {
	return &models.User{
		Name:   "Test User",
		Email:  "test@example.com",
		Avatar: sql.NullString{String: "gravatar:test", Valid: true},
		Cached: fields.Timestamp{},
	}
}

// UpdateUser mutates a user row for update roundtrip tests.
func UpdateUser(u *models.User) {
	u.Name = "Test User 2"
	u.Email = "test2@example.com"
	u.Avatar = sql.NullString{String: "gravatar:test2", Valid: true}
	u.Cached = fields.Time(MockModified)
}

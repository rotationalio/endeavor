package suite

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/storev2/models"
)

// NewUser returns a user row for conformance tests.
func NewUser() *models.User {
	return &models.User{
		Name:   "Test User",
		Email:  "test@example.com",
		Avatar: sql.NullString{String: "gravatar:test", Valid: true},
		Cached: sql.NullTime{},
	}
}

// UpdateUser mutates a user row for update roundtrip tests.
func UpdateUser(u *models.User) {
	u.Name = "Test User 2"
	u.Email = "test2@example.com"
	u.Avatar = sql.NullString{String: "gravatar:test2", Valid: true}
	u.Cached = sql.NullTime{Valid: true, Time: MockModified}
}

// EqualUser compares two user rows for equality.
func EqualUser(a, b *models.User) bool {
	if a == nil || b == nil {
		return a == b
	}

	return a.ID == b.ID &&
		a.Name == b.Name &&
		a.Email == b.Email &&
		a.Avatar == b.Avatar &&
		a.Cached == b.Cached &&
		EqualTime(a.Created, b.Created) &&
		EqualTime(a.Modified, b.Modified)
}

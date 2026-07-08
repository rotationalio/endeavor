package models

import (
	"database/sql"
	"strings"

	"go.rtnl.ai/endeavor/pkg/storev2/resource"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
)

// A User represents cached user data from Quarterdeck in order to associate feedback
// and reviews with authentication information.

type User struct {
	tidal.BaseModel
	Name   string           // The name of the user
	Email  string           // The email of the user
	Avatar sql.NullString   // Avatar hash (usually Gravatar) of the user; may be NULL
	Cached fields.Timestamp // The time this user record was cached (zero = not cached)
}

var _ tidal.Model = (*User)(nil)

//===========================================================================
// Model Methods
//===========================================================================

var userFields = [7]string{
	"id",
	"name",
	"email",
	"avatar",
	"cached",
	"created",
	"modified",
}

func (u *User) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(
		&u.ID,
		&u.Name,
		&u.Email,
		&u.Avatar,
		&u.Cached,
		&u.Created,
		&u.Modified,
	)
}

// ReviewerScan is used with the ListUsersExcludingExperimentReviewers db store method
// to scan the user data without the cached timestamp.
func (u *User) ReviewerScan(scanner tidal.Scanner) error {
	return scanner.Scan(
		&u.ID,
		&u.Name,
		&u.Email,
		&u.Avatar,
		&u.Created,
		&u.Modified,
	)
}

func (u *User) Fields(_ tidal.Operation) []string {
	return userFields[:]
}

func (u *User) Params(op tidal.Operation) []sql.NamedArg {
	switch op {
	case tidal.Update:
		return []sql.NamedArg{
			{Name: "name", Value: u.Name},
			{Name: "email", Value: u.Email},
			{Name: "avatar", Value: u.Avatar},
			{Name: "cached", Value: u.Cached},
			{Name: "modified", Value: u.Modified},
			{Name: "id", Value: u.ID},
		}
	default:
		return []sql.NamedArg{
			{Name: "id", Value: u.ID},
			{Name: "name", Value: u.Name},
			{Name: "email", Value: u.Email},
			{Name: "avatar", Value: u.Avatar},
			{Name: "cached", Value: u.Cached},
			{Name: "created", Value: u.Created},
			{Name: "modified", Value: u.Modified},
		}
	}
}

// Compare provides a stable total ordering over all persisted User fields.
func (u *User) Compare(other *User) int {
	if u == nil || other == nil {
		if u == other {
			return 0
		}
		if u == nil {
			return -1
		}
		return 1
	}

	if c := u.BaseModel.Compare(other.BaseModel); c != 0 {
		return c
	}
	if c := strings.Compare(u.Name, other.Name); c != 0 {
		return c
	}
	if c := strings.Compare(u.Email, other.Email); c != 0 {
		return c
	}
	if c := CompareNullString(u.Avatar, other.Avatar); c != 0 {
		return c
	}
	if c := u.Cached.Compare(other.Cached); c != 0 {
		return c
	}
	if c := u.Created.Compare(other.Created); c != 0 {
		return c
	}
	return u.Modified.Compare(other.Modified)
}

// Equal reports whether two User values are field-for-field identical.
func (u *User) Equal(other *User) bool {
	if u == nil || other == nil {
		return u == other
	}
	return u.Compare(other) == 0
}

//============================================================================
// Resource
//============================================================================

func (u *User) Resource() resource.Resource {
	return resource.User
}

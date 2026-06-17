package models

import (
	"database/sql"

	"go.rtnl.ai/tidal"
)

// A User represents cached user data from Quarterdeck in order to associate feedback
// and reviews with authentication information.

type User struct {
	tidal.BaseModel
	Name   string         // The name of the user
	Email  string         // The email of the user
	Avatar sql.NullString // Avatar hash (usually Gravatar) of the user; may be NULL
	Cached sql.NullTime   // The time this user record was cached; may be NULL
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

func (u *User) Scan(op tidal.Operation, scanner tidal.Scanner) error {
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

func (u *User) Fields(op tidal.Operation) []string {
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

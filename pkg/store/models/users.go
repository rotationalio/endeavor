package models

import "database/sql"

// A User represents cached user data from Quarterdeck in order to associate feedback
// and reviews with authentication information.
type User struct {
	BaseModel
	Name   string         `json:"name"`   // The name of the user
	Email  string         `json:"email"`  // The email of the user
	Avatar sql.NullString `json:"avatar"` // Avatar hash (usually Gravatar) of the user; may be NULL
	Cached sql.NullTime   `json:"cached"` // The time this user record was cached; may be NULL
}

var _ Model = (*User)(nil)

type UserPage struct {
	Page
	Users []*User
}

//===========================================================================
// Database Methods
//===========================================================================

// Prepare updates the ID and timestamps of the base model.
func (u *User) Prepare() (created bool, err error) {
	return u.BaseModel.Prepare()
}

func (u *User) Scan(scanner Scanner) error {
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

func (u *User) ReviewerScan(scanner Scanner) error {
	return scanner.Scan(
		&u.ID,
		&u.Name,
		&u.Email,
		&u.Avatar,
		&u.Created,
		&u.Modified,
	)
}

func (u *User) Params() []any {
	return []any{
		u.ID,
		u.Name,
		u.Email,
		u.Avatar,
		u.Cached,
		u.Created,
		u.Modified,
	}
}

func (u *User) UpdateParams() []any {
	return []any{
		u.Name,
		u.Email,
		u.Avatar,
		u.Cached,
		u.Modified,
		u.ID,
	}
}

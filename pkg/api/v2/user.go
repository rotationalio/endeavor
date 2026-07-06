package api

// User API types and conversions for storev2 users.

import (
	"strings"
	"time"

	"go.rtnl.ai/confire/validate"
	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// User Types
//=============================================================================

// User is the API representation of a storev2 user.
type User struct {
	ID       ulid.ULID `json:"id,omitzero"`
	Name     string    `json:"name"`
	Email    string    `json:"email"`
	Avatar   string    `json:"avatar,omitzero"`
	Created  time.Time `json:"created,omitzero"`
	Modified time.Time `json:"modified,omitzero"`
}

// UserList is the paginated list response for users.
type UserList struct {
	Page  *paging.Page `json:"page"`
	Users []*User      `json:"users"`
}

// UserListQuery binds list query parameters for users.
type UserListQuery struct {
	paging.PageQuery
}

//=============================================================================
// User Constructors
//=============================================================================

// NewUser converts a store user into an API user.
func NewUser(u *models.User) *User {
	if u == nil {
		return nil
	}

	return &User{
		ID:       u.ID,
		Name:     u.Name,
		Email:    u.Email,
		Avatar:   stringValue(u.Avatar),
		Created:  u.Created.Time(),
		Modified: u.Modified.Time(),
	}
}

// NewUserList builds a paginated user list response.
func NewUserList(users []*models.User, query *paging.PageQuery) *UserList {
	out := &UserList{
		Page:  paging.NewPage(query),
		Users: make([]*User, 0, len(users)),
	}

	for _, u := range users {
		if u == nil {
			continue
		}
		out.Users = append(out.Users, NewUser(u))
	}

	return out
}

//=============================================================================
// User Conversions
//=============================================================================

// Normalize trims user-controlled string fields before validation or conversion.
func (u *User) Normalize() {
	if u == nil {
		return
	}

	u.Name = strings.TrimSpace(u.Name)
	u.Email = strings.TrimSpace(u.Email)
	u.Avatar = strings.TrimSpace(u.Avatar)
}

// Model converts the API user into a store user.
func (u *User) Model() (*models.User, error) {
	if u == nil {
		return nil, nil
	}

	u.Normalize()

	return &models.User{
		BaseModel: tidal.BaseModel{ID: u.ID, Created: fields.Time(u.Created), Modified: fields.Time(u.Modified)},
		Name:      u.Name,
		Email:     u.Email,
		Avatar:    nullString(u.Avatar),
	}, nil
}

//=============================================================================
// User Validation
//=============================================================================

// Validate checks user payload constraints for create or update requests.
func (u *User) Validate(create bool) (err error) {
	u.Normalize()

	if create && !u.ID.IsZero() {
		err = errors.ValidationError(err, errors.ReadOnlyField("id"))
	}
	if !create && u.ID.IsZero() {
		err = errors.ValidationError(err, errors.MissingField("id"))
	}
	if !u.Created.IsZero() {
		err = errors.ValidationError(err, errors.ReadOnlyField("created"))
	}
	if !u.Modified.IsZero() {
		err = errors.ValidationError(err, errors.ReadOnlyField("modified"))
	}
	if u.Name == "" {
		err = errors.ValidationError(err, errors.MissingField("name"))
	}
	if u.Email == "" {
		err = errors.ValidationError(err, errors.MissingField("email"))
	}
	if u.Avatar != "" {
		if verr := validate.Validate(u.Avatar); verr != nil {
			err = errors.ValidationError(err, errors.IncorrectField("avatar", verr.Error()))
		}
	}
	return err
}

//=============================================================================
// User Methods
//=============================================================================

// IsZero returns true if the user is zero-valued.
func (u *User) IsZero() bool {
	return u == nil || (u.ID.IsZero() && u.Name == "" && u.Email == "" && u.Avatar == "")
}

// DisplayName returns the user's display name.
func (u *User) DisplayName() string {
	if u.Name != "" {
		return u.Name
	}
	return u.Email
}

package api

import (
	"go.rtnl.ai/endeavor/pkg/api/v1/paging"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

// Represents user info populated from the server
type User struct {
	ID     ulid.ULID `json:"id"`
	Name   string    `json:"name"`
	Email  string    `json:"email"`
	Avatar string    `json:"avatar"`
}

func NewUser(u *models.User) *User {
	return &User{
		ID:     u.ID,
		Name:   u.Name,
		Email:  u.Email,
		Avatar: u.Avatar,
	}
}

// Returns if the user details are empty
func (u User) IsZero() bool {
	return u.ID.IsZero() && u.Name == "" && u.Email == "" && u.Avatar == ""
}

// Returns a display name for the user
func (u User) DisplayName() string {
	if u.Name != "" {
		return u.Name
	}
	return u.Email
}

// Returns a [models.User].
func (u User) Model() *models.User {
	return &models.User{
		BaseModel: models.BaseModel{
			ID: u.ID,
		},
		Name:   u.Name,
		Email:  u.Email,
		Avatar: u.Avatar,
	}
}

type UserListQuery struct {
	paging.PageQuery
}

type UserList struct {
	Page  *paging.Page `json:"page,omitempty"`
	Users []*User      `json:"users"`
}

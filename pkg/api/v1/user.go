package api

import "go.rtnl.ai/ulid"

// Represents user info populated from the server
type User struct {
	UserID ulid.ULID `json:"user_id"`
	Author string    `json:"author"`
	Avatar string    `json:"avatar"`
}

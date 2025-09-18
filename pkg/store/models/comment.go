package models

import "go.rtnl.ai/ulid"

// Comments are not stored in their individual tables, but rather inline with the
// document they're commenting on (e.g. generations or experiments).
//
// TODO: We're inlining the author information into the comment but this should be
// retrieved from the database in case gravatars or names change. This requires Honu
// before we can implement it properly.
type Comment struct {
	BaseModel
	Content string    `json:"content"` // The content of the comment (usually in Markdown)
	UserID  ulid.ULID `json:"user_id"` // The ID of the user who made the comment
	Author  string    `json:"author"`  // The name of the user who made the comment
	Avatar  string    `json:"avatar"`  // The avatar URL of the user who made the comment
}

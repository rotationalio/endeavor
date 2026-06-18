package models

import "go.rtnl.ai/tidal"

// Licenses are the legal agreements that models are subject to.
type License struct {
	tidal.BaseModel
	Name     string // Name of the license
	Slug     string // Slug for reference in URLs
	License  string // Full text of the license agreement
	Category string // License category (e.g. permissive, copyleft)
}

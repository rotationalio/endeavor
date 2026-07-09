package resource

import "go.rtnl.ai/ulid"

// Reference associates a resource with a foreign key ID.
type Reference struct {
	Resource Resource
	ID       ulid.ULID
}

func (r Reference) TableName() string {
	return r.Resource.String() + "s"
}

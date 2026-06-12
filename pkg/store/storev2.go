package store

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models/v1"
)

type ModelStore[M models.Model] interface {
	List(context.Context, Filter) (Cursor[M], error)
	Create(context.Context, *M) error
	Retrieve(context.Context, any) (*M, error)
	Update(context.Context, *M) error
	Delete(context.Context, any) error
}

type Filter interface {
	Where() []string
	Args() []any
	Order() []string
	Limit() int
	Offset() int
}

type Cursor[M models.Model] interface {
	Next() bool
	Close() error
	Value() (*M, error)
	Err() error
}

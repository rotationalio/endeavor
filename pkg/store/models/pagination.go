package models

import (
	"github.com/rotationalio/endeavor/pkg/pagination"
	"go.rtnl.ai/ulid"
)

type TestCasePage struct {
	PrevPage  *ULIDCursor
	TestCases []*TestCase
}

type RunPage struct {
	PrevPage *ULIDCursor
	Runs     []*Run
}

type PromptTemplatePage struct {
	PrevPage        *ULIDCursor
	PromptTemplates []*PromptTemplate
}

type ModelPage struct {
	PrevPage *ULIDCursor
	Models   []*Model
}

type ModelResultPage struct {
	PrevPage     *ULIDCursor
	ModelResults []*ModelResult
}

type TaskTemplatePage struct {
	PrevPage      *ULIDCursor
	TaskTemplates []*TaskTemplate
}

// ULIDCursor embeds a pagination cursor in order to access ULIDs instead of strings
// for pagination.
// TODO: Create a cursor interface to avoid duplicating the indices.
type ULIDCursor struct {
	StartIndex ulid.ULID
	EndIndex   ulid.ULID
	cursor     *pagination.Cursor
}

func NewULIDCursor(start, end ulid.ULID, pageSize uint32) *ULIDCursor {
	return &ULIDCursor{
		StartIndex: start,
		EndIndex:   end,
		cursor:     pagination.New(start.String(), end.String(), pageSize),
	}
}

func ParseULIDCursor(token string) (cursor *ULIDCursor, err error) {
	cursor = &ULIDCursor{}
	if cursor.cursor, err = pagination.Parse(token); err != nil {
		return nil, err
	}

	if cursor.StartIndex, err = ulid.Parse(cursor.cursor.StartIndex); err != nil {
		return nil, err
	}

	if cursor.EndIndex, err = ulid.Parse(cursor.cursor.EndIndex); err != nil {
		return nil, err
	}
	return cursor, nil
}

func (c *ULIDCursor) PageSize() uint32 {
	return c.cursor.PageSize
}

func (c *ULIDCursor) Token() (string, error) {
	return c.cursor.Token()
}

package models

import (
	"github.com/rotationalio/endeavor/pkg/pagination"
	"go.rtnl.ai/ulid"
)

type Page struct {
	PrevPage *ULIDCursor
	NextPage *ULIDCursor
}

// Create a new Page with new pagination cursors derived from current page info.
func NewPage(page *ULIDCursor, start, end ulid.ULID, numResults uint32) (p Page) {
	p = Page{}
	if !page.EndIndex.IsZero() || page.StartIndex.IsZero() {
		// Handle forwards pagination
		if numResults > 0 {
			if !page.StartIndex.IsZero() {
				p.PrevPage = NewULIDCursor(start, ulid.Null, page.PageSize())
			}
			if numResults > page.PageSize() {
				p.NextPage = NewULIDCursor(start, end, page.PageSize())
			}
		} else {
			p.PrevPage = page
		}
	} else {
		// Handle backwards pagination
		if numResults > 0 {
			p.NextPage = NewULIDCursor(end, start, page.PageSize())
			if numResults > page.PageSize() {
				p.PrevPage = NewULIDCursor(end, ulid.Null, page.PageSize())
			}
		} else {
			p.NextPage = page
		}
	}

	return p
}

type DocumentPage struct {
	Page
	Documents []*Document
}

type AgentPage struct {
	Page
	Agents []*Agent
}

type WorkflowPage struct {
	Page
	Workflows []*Workflow
}

type TaskPage struct {
	Page
	Tasks []*Task
}

type ExperimentPage struct {
	Page
	Experiments []*Experiment
}

type TestCasePage struct {
	Page
	TestCases []*TestCase
}

type RunPage struct {
	Page
	Runs []*Run
}

type PromptTemplatePage struct {
	Page
	PromptTemplates []*PromptTemplate
}

type MetricPage struct {
	Page
	Metrics []*Metric
}

type ModelPage struct {
	Page
	Models []*LLM
}

type GenerationPage struct {
	Page
	Generations []*Generation
}

type TaskTemplatePage struct {
	Page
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

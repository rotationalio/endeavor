package store

import (
	"database/sql"
	"io"

	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/conn"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

// Used to connect to a database backend such as Postgres or SQLite.
type Backend interface {
	io.Closer
	conn.Beginner
}

// TODO: implement tidal pagination so that the AgentStore can return a tidal.Page[*models.Agent]
type AgentStore interface {
	ListAgents(filter.ListFilter) (tidal.Cursor[*models.Agent], error)
	CreateAgent(*models.Agent) (sql.Result, error)
	AgentExists(sql.NamedArg) (ulid.ULID, error)
	RetrieveAgent(sql.NamedArg) (*models.Agent, error)
	UpdateAgent(*models.Agent) error
	DeleteAgent(sql.NamedArg) (sql.Result, error)
}

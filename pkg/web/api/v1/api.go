package api

import (
	"context"

	"go.rtnl.ai/ulid"
)

// Client defines the client interface for the API.
type Client interface {
	// Status
	Status(context.Context) (*StatusReply, error)

	// Experiments
	ListExperiments(context.Context) (*ExperimentList, error)
	GetExperiment(context.Context, ulid.ULID) (*Experiment, error)
	CreateExperiment(context.Context, *Experiment) (*Experiment, error)
	UpdateExperiment(context.Context, *Experiment) (*Experiment, error)
	DeleteExperiment(context.Context, ulid.ULID) error
}

// Reply contains standard fields for generic API replies.
type Reply struct {
	Success     bool        `json:"success"`
	Error       string      `json:"error,omitempty"`
	ErrorDetail ErrorDetail `json:"error_detail,omitempty"`
}

// Returned on status requests.
type StatusReply struct {
	Status  string `json:"status"`
	Uptime  string `json:"uptime,omitempty"`
	Version string `json:"version,omitempty"`
}

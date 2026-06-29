package client

import (
	"time"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/ulid"
)

const DefaultTimeout = 128 * time.Second

// Config manages the configuration for a client (MCP, inference, etc.).
type Config struct {
	ID          ulid.ULID       `json:"id" yaml:"id" msg:"id"`                                                          // The ID of the client
	Type        enum.ClientType `json:"type" yaml:"type" msg:"type"`                                                    // The type of the client
	Name        string          `json:"name" yaml:"name" msg:"name"`                                                    // The name of the client
	Endpoint    string          `json:"endpoint" yaml:"endpoint" msg:"endpoint"`                                        // The endpoint URL of the client
	Credentials *Credentials    `json:"credentials,omitempty" yaml:"credentials,omitempty" msg:"credentials,omitempty"` // The optional credentials of the client
}

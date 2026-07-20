package config

import (
	"net/url"
	"time"

	"go.rtnl.ai/confire"
	"go.rtnl.ai/endeavor/pkg/coffer/credentials"
	"go.rtnl.ai/endeavor/pkg/horizon/client/auth"
)

// BeaconConfig specifies the configuration for Beacon fixture refresh.
type BeaconConfig struct {
	BeaconURL   string                  `split_words:"true" default:"" desc:"the base URL of the Beacon fixture API"`
	BeaconTTL   time.Duration           `split_words:"true" default:"0s" desc:"how often Beacon fixtures should be refreshed"`
	Credentials credentials.Credentials `desc:"the credentials for the beacon client; must use the basic auth type when Beacon refresh is enabled"`
}

// Validate validates Beacon settings if they are configured.
func (c BeaconConfig) Validate() (err error) {
	if c.BeaconURL != "" {
		u, perr := url.Parse(c.BeaconURL)
		if perr != nil || u.Scheme == "" || u.Host == "" {
			err = confire.Join(err, confire.Invalid("", "beaconURL", "must be a complete URL"))
		}
	}

	if c.BeaconTTL != 0 && (c.BeaconTTL < time.Minute || c.BeaconTTL > 24*time.Hour) {
		err = confire.Join(err, confire.Invalid("", "beaconTTL", "must be between 1m and 24h"))
	}

	if c.Credentials.Type() != auth.AuthTypeUnknown {
		if c.Credentials.Type() != auth.AuthTypeBasic {
			err = confire.Join(err, confire.Invalid("", "credentials", "must use the basic auth type"))
		} else if _, _, cerr := c.Credentials.Basic(); cerr != nil {
			err = confire.Join(err, confire.Invalid("", "credentials", cerr.Error()))
		}
	}

	return err
}

// ReadyForFetch returns true when we can fetch the task archive from Beacon.
func (c BeaconConfig) ReadyForFetch() bool {
	if c.BeaconURL == "" {
		return false
	}
	_, _, err := c.Credentials.Basic()
	return err == nil
}

// RefreshEnabled returns true when Beacon fixture refresh should be scheduled.
func (c BeaconConfig) RefreshEnabled() bool {
	return c.BeaconTTL != 0 && c.ReadyForFetch()
}

// GetBasicAuth returns the configured Beacon Basic auth credentials.
func (c BeaconConfig) GetBasicAuth() (username, password string) {
	// We already validated that the credentials are basic auth.
	username, password, _ = c.Credentials.Basic()
	return username, password
}

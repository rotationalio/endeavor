package config

import (
	"net/url"
	"time"

	"go.rtnl.ai/confire"
	"go.rtnl.ai/endeavor/pkg/coffer/credentials"
	"go.rtnl.ai/x/semver"
)

// BeaconConfig specifies the configuration for Beacon fixture refresh.
type BeaconConfig struct {
	URL            string             `split_words:"true" default:"" desc:"the base URL of the Beacon fixture API"`
	TTL            time.Duration      `split_words:"true" default:"0s" desc:"how often Beacon fixtures should be refreshed"`
	Credentials    credentials.Config `desc:"the credentials for the beacon client; must use the basic auth type when Beacon refresh is enabled"`
	CompassVersion string             `split_words:"true" default:"" desc:"the specific semver version of the Compass fixture to use; if empty, the beacon client will retrieve the latest fixture for the Endeavor version running"`
}

// Validate validates Beacon settings if they are configured.
func (c BeaconConfig) Validate() (err error) {
	if c.URL != "" {
		u, perr := url.Parse(c.URL)
		if perr != nil || u.Scheme == "" || u.Host == "" {
			err = confire.Join(err, confire.Invalid("", "beaconURL", "must be a complete URL"))
		}
	}

	if c.TTL != 0 && (c.TTL < time.Minute || c.TTL > 24*time.Hour) {
		err = confire.Join(err, confire.Invalid("", "beaconTTL", "must be between 1m and 24h"))
	}

	if verr := c.Credentials.Validate("credentials"); verr != nil {
		err = confire.Join(err, verr)
	}

	if c.CompassVersion != "" {
		if _, err = semver.Parse(c.CompassVersion); err != nil {
			err = confire.Join(err, confire.Invalid("", "compassVersion", "must be a valid semver version"))
		}
	}

	return err
}

// ReadyForFetch returns true when we can fetch the task archive from Beacon.
func (c BeaconConfig) ReadyForFetch() bool {
	if c.URL == "" {
		return false
	}

	creds := c.Credentials.Credentials()
	_, _, err := creds.Basic()
	return err == nil
}

// RefreshEnabled returns true when Beacon fixture refresh should be scheduled.
func (c BeaconConfig) RefreshEnabled() bool {
	return c.TTL != 0 && c.ReadyForFetch()
}

// GetBasicAuth returns the configured Beacon Basic auth credentials.
func (c BeaconConfig) GetBasicAuth() (username, password string) {
	// We already validated that the credentials are basic auth.
	creds := c.Credentials.Credentials()
	username, password, _ = creds.Basic()
	return username, password
}

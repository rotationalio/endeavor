package config

import (
	"net/url"
	"time"

	"go.rtnl.ai/confire"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/horizon/client"
)

// BeaconConfig specifies the configuration for Beacon fixture refresh.
type BeaconConfig struct {
	BeaconURL   string             `split_words:"true" default:"" desc:"the base URL of the Beacon fixture API"`
	BeaconTTL   time.Duration      `split_words:"true" default:"0s" desc:"how often Beacon fixtures should be refreshed"`
	Credentials client.Credentials `required:"true" desc:"the credentials for the beacon client; must use the basic auth type when Beacon refresh is enabled"`
}

// Validate validates the Beacon refresh configuration when refresh is enabled.
func (c BeaconConfig) Validate() (err error) {
	if !c.RefreshEnabled() {
		return nil
	}

	if c.BeaconURL == "" {
		err = confire.Join(err, confire.Required("", "beaconURL"))
	} else if u, perr := url.Parse(c.BeaconURL); perr != nil || u.Scheme == "" || u.Host == "" {
		err = confire.Join(err, confire.Invalid("", "beaconURL", "must be a complete URL"))
	}

	if c.BeaconTTL < time.Minute || c.BeaconTTL > 24*time.Hour {
		err = confire.Join(err, confire.Invalid("", "beaconTTL", "must be between 1m and 24h"))
	}

	// Require basic auth credentials
	if c.Credentials.Type != enum.CredentialsTypeBasic {
		err = confire.Join(err, confire.Invalid("", "credentials", "must use the basic auth type"))
	} else if _, _, cerr := c.Credentials.GetBasicAuth(); cerr != nil {
		err = confire.Join(err, confire.Invalid("", "credentials", cerr.Error()))
	}

	return err
}

// RefreshEnabled returns true when Beacon fixture refresh should be scheduled.
func (c BeaconConfig) RefreshEnabled() bool {
	return c.BeaconURL != "" && c.BeaconTTL != 0
}

// GetBasicAuth returns the configured Beacon Basic auth credentials.
func (c BeaconConfig) GetBasicAuth() (username, password string) {
	// We already validated that the credentials are basic auth.
	username, password, _ = c.Credentials.GetBasicAuth()
	return username, password
}

package internal

import "go.rtnl.ai/endeavor/pkg/horizon/client/auth"

type CredentialsWire struct {
	Type         auth.Type `json:"type" yaml:"type"`
	APIKey       string    `json:"api_key,omitempty" yaml:"apikey,omitempty"`
	Organization string    `json:"organization,omitempty" yaml:"organization,omitempty"`
	Project      string    `json:"project,omitempty" yaml:"project,omitempty"`
	Token        string    `json:"token,omitempty" yaml:"token,omitempty"`
	Username     string    `json:"username,omitempty" yaml:"username,omitempty"`
	Password     string    `json:"password,omitempty" yaml:"password,omitempty"`
	ClientID     string    `json:"client_id,omitempty" yaml:"clientID,omitempty"`
	ClientSecret string    `json:"client_secret,omitempty" yaml:"clientSecret,omitempty"`
	RefreshToken string    `json:"refresh_token,omitempty" yaml:"refreshToken,omitempty"`
}

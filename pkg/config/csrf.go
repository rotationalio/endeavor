package config

import (
	"crypto/rand"
	"encoding/hex"
	"time"

	"go.rtnl.ai/confire"
)

// CSRFConfig controls browser CSRF protection.
type CSRFConfig struct {
	Disable   bool          `split_words:"true" default:"false" desc:"disable browser CSRF protection; not recommended"`
	Namespace string        `split_words:"true" default:"endeavor" desc:"the namespace used for browser CSRF cookie and header names"`
	CookieTTL time.Duration `split_words:"true" default:"15m" desc:"the duration for which CSRF tokens are valid"`
	Secret    string        `required:"false" desc:"a hexadecimal secret key for signing CSRF tokens; if omitted a random key will be generated"`
}

func (c CSRFConfig) Validate() (err error) {
	if c.Disable {
		return nil
	}

	if c.CookieTTL <= 0 {
		err = confire.Join(err, confire.Required("csrf", "cookieTTL"))
	}

	if c.Secret != "" {
		secret, perr := hex.DecodeString(c.Secret)
		if perr != nil {
			err = confire.Join(err, confire.Invalid("csrf", "secret", "could not parse secret: %v", perr))
		} else if len(secret) < 32 {
			err = confire.Join(err, confire.Invalid("csrf", "secret", "must be at least 32 bytes long"))
		}
	}

	return err
}

func (c CSRFConfig) GetSecret() []byte {
	var secret []byte
	if c.Secret != "" {
		secret, _ = hex.DecodeString(c.Secret)
	} else {
		secret = make([]byte, 65)
		rand.Read(secret)
	}
	return secret
}

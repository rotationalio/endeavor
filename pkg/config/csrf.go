package config

import (
	"net/url"
	"strings"

	"go.rtnl.ai/confire"
	csrf "go.rtnl.ai/gimlet/csrf/secfetch"
)

// CSRFConfig controls Fetch Metadata CSRF protection for application routes.
type CSRFConfig struct {
	Disabled                 bool     `default:"false" desc:"log CSRF rejections without blocking requests"`
	Namespace                string   `default:"endeavor" desc:"the namespace used for the CSRF error response header"`
	SafeHTTPMethods          []string `split_words:"true" default:"GET,HEAD,OPTIONS" desc:"safe HTTP methods that bypass CSRF checks"`
	ExpectedOrigins          []string `split_words:"true" desc:"exact browser-facing HTTP(S) origins trusted for same-site requests and Origin/Referer checks"`
	AllowMissingMetadata     bool     `split_words:"true" default:"false" desc:"allow requests missing Fetch Metadata without a trusted Origin or Referer"`
	AllowUnknownSite         bool     `split_words:"true" default:"false" desc:"allow unrecognized Sec-Fetch-Site values"`
	AllowSiteNone            bool     `split_words:"true" default:"false" desc:"allow unsafe requests with Sec-Fetch-Site: none"`
	AllowedFetchModes        []string `split_words:"true" desc:"allowed Sec-Fetch-Mode values; empty is unrestricted"`
	AllowedFetchDestinations []string `split_words:"true" desc:"allowed Sec-Fetch-Dest values; empty is unrestricted"`
	RequireFetchMode         bool     `split_words:"true" default:"false" desc:"require Sec-Fetch-Mode on unsafe requests"`
	RequireFetchDestination  bool     `split_words:"true" default:"false" desc:"require Sec-Fetch-Dest on unsafe requests"`
}

// Validate requires exact HTTP(S) browser origins and limits safe-method exemptions to Gimlet's supported methods.
func (c CSRFConfig) Validate() (err error) {
	for _, origin := range c.ExpectedOrigins {
		u, perr := url.Parse(origin)
		if perr != nil || u.Scheme != "http" && u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || strings.Contains(origin, "*") {
			err = confire.Join(err, confire.Invalid("csrf", "expectedOrigins", "origin %q must be an exact http(s) origin", origin))
		}
	}
	for _, method := range c.SafeHTTPMethods {
		switch strings.ToUpper(strings.TrimSpace(method)) {
		case "GET", "HEAD", "OPTIONS":
		default:
			err = confire.Join(err, confire.Invalid("csrf", "safeHTTPMethods", "method %q must be GET, HEAD, or OPTIONS", method))
		}
	}
	return err
}

// Options maps Endeavor's CSRF policy configuration to Gimlet, using log-only mode when Disabled is true.
func (c CSRFConfig) Options() []csrf.Option {
	opts := []csrf.Option{
		csrf.WithLogOnly(c.Disabled),
		csrf.WithNamespace(c.Namespace),
		csrf.WithExpectedOrigins(c.ExpectedOrigins),
		csrf.WithAllowMissingMetadata(c.AllowMissingMetadata),
		csrf.WithAllowUnknownSite(c.AllowUnknownSite),
		csrf.WithAllowSiteNone(c.AllowSiteNone),
		csrf.WithAllowedFetchModes(c.AllowedFetchModes),
		csrf.WithAllowedFetchDestinations(c.AllowedFetchDestinations),
		csrf.WithRequireFetchMode(c.RequireFetchMode),
		csrf.WithRequireFetchDestination(c.RequireFetchDestination),
	}
	if c.SafeHTTPMethods != nil {
		opts = append(opts, csrf.WithSafeHTTPMethods(c.SafeHTTPMethods))
	}
	return opts
}

// ErrorHeader returns Gimlet's response header name for the configured namespace.
func (c CSRFConfig) ErrorHeader() string {
	namespace := strings.ToLower(strings.TrimSpace(c.Namespace))
	if namespace == "" {
		return csrf.ErrorHeader
	}

	var normalized strings.Builder
	for _, char := range namespace {
		switch {
		case char >= 'a' && char <= 'z', char >= '0' && char <= '9', char == '-', char == '_':
			normalized.WriteRune(char)
		default:
			normalized.WriteByte('_')
		}
	}
	name := normalized.String()
	return "X-" + strings.ToUpper(name[:1]) + name[1:] + "-CSRF-Error"
}

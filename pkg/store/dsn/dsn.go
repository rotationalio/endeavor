package dsn

import (
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"

	"go.rtnl.ai/endeavor/pkg/errors"
)

// Supported schemes by this package.
const (
	Mock     = "mock"
	Honu     = "honu"
	Postgres = "postgres"
)

// Supported options by this package.
const (
	ReadOnly = "readonly"
)

// DSN (data source name) represents the parsed components of an embedded database or
// database management service and is used to easily establish a connection to the db.
type DSN struct {
	Scheme   string
	Host     string
	Path     string
	Username string
	Password string
	ReadOnly bool
	Options  map[string]string
}

// Parse a string based DSN into its constituent parts, creating a structured
// representation that can be used to make an actual database connection.
func Parse(uri string) (dsn *DSN, err error) {
	if uri == "" {
		return nil, errors.ErrDSNParse
	}

	var u *url.URL
	if u, err = url.Parse(uri); err != nil {
		return nil, fmt.Errorf("%w: %w", errors.ErrDSNParse, err)
	}

	if u.Scheme == "" {
		return nil, errors.ErrMissingScheme
	}

	if u.Host == "" && u.Path == "" {
		return nil, errors.ErrMissingHostOrPath
	}

	dsn = &DSN{
		Scheme: u.Scheme,
		Host:   u.Host,
		Path:   strings.TrimPrefix(u.Path, "/"),
	}

	if u.User != nil {
		dsn.Username = u.User.Username()
		if dsn.Password, _ = u.User.Password(); dsn.Password == "" {
			dsn.Password = ""
		}
	}

	// Add any options represented as query parameters.
	if params := u.Query(); len(params) > 0 {
		dsn.Options = make(map[string]string, len(params))
		for k, v := range params {
			switch strings.ToLower(k) {
			case ReadOnly:
				if dsn.ReadOnly, err = strconv.ParseBool(v[0]); err != nil {
					return nil, fmt.Errorf("could not parse read only option: %w", err)
				}
			default:
				dsn.Options[k] = v[0]
			}
		}
	} else {
		dsn.Options = make(map[string]string, 0)
	}

	return dsn, nil
}

func (d *DSN) String() string {
	u := &url.URL{
		Scheme: d.Scheme,
		Host:   d.Host,
		Path:   "/" + d.Path,
	}

	if d.Username != "" || d.Password != "" {
		u.User = url.UserPassword(d.Username, d.Password)
	}

	if len(d.Options) > 0 {
		q := u.Query()
		for k, v := range d.Options {
			q.Set(k, v)
		}
		u.RawQuery = q.Encode()
	}

	return u.String()
}

func (d *DSN) HostPort() (string, int, error) {
	host, port, err := net.SplitHostPort(d.Host)
	if err != nil {
		return "", 0, err
	}

	portInt, err := strconv.Atoi(port)
	if err != nil {
		return "", 0, err
	}

	return host, portInt, nil
}

func (d *DSN) Clone() *DSN {
	clone := &DSN{
		Scheme:   d.Scheme,
		Host:     d.Host,
		Path:     d.Path,
		Username: d.Username,
		Password: d.Password,
		ReadOnly: d.ReadOnly,
		Options:  make(map[string]string, len(d.Options)),
	}
	for key, value := range d.Options {
		clone.Options[key] = value
	}
	return clone
}

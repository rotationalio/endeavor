// Package httpx holds small HTTP JSON helpers shared by oauth/client subpackages.
package httpx

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

const MaxJSONBody = 1 << 20

// Get performs GET and unmarshals JSON into T. Returns status and error; err may wrap
// body-too-large or non-200 without using fmt.Errorf in callers.
func Get[T any](ctx context.Context, c *http.Client, reqURL string, errBodyTooLarge, errBadStatus error) (*T, int, error) {
	if c == nil {
		c = http.DefaultClient
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, 0, err
	}
	resp, err := c.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, MaxJSONBody+1))
	if err != nil {
		return nil, resp.StatusCode, err
	}
	if len(body) > MaxJSONBody {
		return nil, resp.StatusCode, errBodyTooLarge
	}
	if resp.StatusCode != http.StatusOK {
		return nil, resp.StatusCode, errors.Join(errBadStatus, &StatusError{Code: resp.StatusCode})
	}
	var out T
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, resp.StatusCode, err
	}
	return &out, resp.StatusCode, nil
}

// Post posts JSON payload and unmarshals response into T.
func Post[T any](ctx context.Context, c *http.Client, reqURL string, payload any,
	errBodyTooLarge, errFailed, errDecode error,
) (*T, error) {
	if c == nil {
		c = http.DefaultClient
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, reqURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(io.LimitReader(resp.Body, MaxJSONBody+1))
	if err != nil {
		return nil, err
	}
	if len(respBody) > MaxJSONBody {
		return nil, errBodyTooLarge
	}
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		snippet := strings.TrimSpace(string(respBody))
		if len(snippet) > 512 {
			snippet = snippet[:512] + "…"
		}
		return nil, errors.Join(errFailed, &RegistrationResponseError{StatusCode: resp.StatusCode, BodySnippet: snippet})
	}
	var out T
	if err := json.Unmarshal(respBody, &out); err != nil {
		return nil, errors.Join(errDecode, err)
	}
	return &out, nil
}

// StatusError records a non-200 HTTP status for metadata GET requests.
type StatusError struct {
	Code int
}

func (e *StatusError) Error() string {
	return "http status " + strconv.Itoa(e.Code)
}

// RegistrationResponseError records a failed DCR HTTP response body snippet.
type RegistrationResponseError struct {
	StatusCode  int
	BodySnippet string
}

func (e *RegistrationResponseError) Error() string {
	return "registration http status " + strconv.Itoa(e.StatusCode)
}

// AllowedMetadataURL returns true if the URL is valid HTTPS, or HTTP on localhost/loopback.
func AllowedMetadataURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	if u.Scheme == "https" {
		return true
	}
	if u.Scheme == "http" {
		h := strings.ToLower(u.Hostname())
		return h == "localhost" || h == "127.0.0.1" || strings.HasPrefix(h, "127.")
	}
	return false
}

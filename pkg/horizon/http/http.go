package http

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"

	"go.rtnl.ai/endeavor/pkg"
	"go.rtnl.ai/endeavor/pkg/horizon/client/auth"
	"go.rtnl.ai/endeavor/pkg/horizon/errors"
	endeavorhttp "go.rtnl.ai/endeavor/pkg/http"
)

// ApplyCreds sets HTTP authentication headers on req from cred.
func ApplyCreds(req *http.Request, cred auth.Credential) error {
	if cred == nil || cred.(auth.None).None() {
		return nil
	}

	switch cred.Type() {
	case auth.TypeAPIKey:
		apiKey, err := cred.(auth.APIKey).APIKey()
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+apiKey)
	case auth.TypeToken:
		token, err := cred.(auth.Token).Token()
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+token)
	case auth.TypeBasic:
		username, password, err := cred.(auth.Basic).Basic()
		if err != nil {
			return err
		}
		req.SetBasicAuth(username, password)
	case auth.TypeOpenAIOrganization:
		apiKey, organization, project, err := cred.(auth.OpenAIOrganization).OpenAIOrganization()
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+apiKey)
		if organization != "" {
			req.Header.Set("OpenAI-Organization", organization)
		}
		if project != "" {
			req.Header.Set("OpenAI-Project", project)
		}
	default:
		return errors.Join(errors.ErrUnsupportedCredentialType, errors.Fmt("credential type: %s", cred.Type()))
	}

	return nil
}

// Get performs an authenticated GET request and returns the response body.
func Get(ctx context.Context, url string, cred auth.Credential) ([]byte, error) {
	req, err := endeavorhttp.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", fmt.Sprintf("Endeavor/%s", pkg.Version(true)))
	req.Header.Set("Accept", "application/json")

	if err = ApplyCreds(req, cred); err != nil {
		return nil, err
	}

	resp, err := endeavorhttp.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, errors.Join(
			errors.ErrRequestFailed,
			errors.Fmt("%s: %s", resp.Status, strings.TrimSpace(string(body))),
		)
	}

	return body, nil
}

// CatalogGet performs an authenticated GET against a catalog endpoint.
// An optional path suffix is appended to catalogEndpoint.
func CatalogGet(ctx context.Context, catalogEndpoint, pathSuffix string, cred auth.Credential) ([]byte, error) {
	if catalogEndpoint == "" {
		return nil, errors.ErrCatalogEndpointRequired
	}

	url := strings.TrimRight(catalogEndpoint, "/")
	if pathSuffix != "" {
		url += "/" + strings.TrimPrefix(pathSuffix, "/")
	}

	return Get(ctx, url, cred)
}

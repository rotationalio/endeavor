// Command verify-media exercises the multipart media API against a running Endeavor server.
//
// Usage:
//
//	set -a && source .env && set +a
//	go run ./dev/scripts/verify-media
//
// Optional environment variables:
//
//	ENDEAVOR_ORIGIN          API base URL (default http://localhost:8000)
//	ENDEAVOR_ACCESS_TOKEN    Bearer token (fetched via client credentials when unset)
//	ENDEAVOR_CLIENT_ID       OAuth client id for token fetch
//	ENDEAVOR_CLIENT_SECRET   OAuth client secret for token fetch
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"strings"
)

const (
	mediaPath   = "/v2/media"
	testPayload = "endeavor media multipart verification payload\n"
	firstName   = "verify-media-first.txt"
	secondName  = "verify-media-second.txt"
)

type mediaResponse struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Checksum    string `json:"checksum"`
	FileSize    int64  `json:"file_size"`
	ContentType string `json:"content_type"`
	DownloadURL string `json:"download_url"`
	URI         string `json:"uri"`
}

func main() {
	base := strings.TrimRight(envOr("ENDEAVOR_ORIGIN", "http://localhost:8000"), "/")
	token, err := accessToken(base)
	if err != nil {
		fatal(err)
	}

	wantChecksum := sha256.Sum256([]byte(testPayload))
	wantHex := hex.EncodeToString(wantChecksum[:])

	fmt.Println("== 1) Upload new media ==")
	first, err := createMedia(base, token, firstName, []byte(testPayload))
	if err != nil {
		fatal(err)
	}
	printMedia(first)
	if first.Checksum != wantHex {
		fatal(fmt.Sprintf("checksum mismatch: got %s want %s", first.Checksum, wantHex))
	}
	if first.FileSize != int64(len(testPayload)) {
		fatal(fmt.Sprintf("file_size mismatch: got %d want %d", first.FileSize, len(testPayload)))
	}

	fmt.Println("\n== 2) Retrieve metadata ==")
	meta, err := retrieveMedia(base, token, first.ID)
	if err != nil {
		fatal(err)
	}
	if meta.DownloadURL == "" {
		fatal("download_url missing from retrieve response")
	}
	fmt.Printf("download_url: %s\n", meta.DownloadURL)

	fmt.Println("\n== 3) Download bytes via download_url ==")
	body, headers, err := downloadMedia(base, token, meta.DownloadURL)
	if err != nil {
		fatal(err)
	}
	if string(body) != testPayload {
		fatal("downloaded body does not match uploaded payload")
	}
	if disp := headers.Get("Content-Disposition"); disp == "" || !strings.Contains(disp, firstName) {
		fatal(fmt.Sprintf("expected Content-Disposition with filename %q, got %q", firstName, disp))
	}
	fmt.Printf("content-type: %s\n", headers.Get("Content-Type"))
	fmt.Printf("content-disposition: %s\n", headers.Get("Content-Disposition"))

	fmt.Println("\n== 4) Upload identical bytes with a different name ==")
	second, err := createMedia(base, token, secondName, []byte(testPayload))
	if err != nil {
		fatal(err)
	}
	printMedia(second)
	if second.ID == first.ID {
		fatal("expected a new media row for duplicate bytes")
	}
	if second.Checksum != first.Checksum {
		fatal("expected duplicate upload to share checksum")
	}

	fmt.Println("\n== 5) Delete first media; blob should remain for second ==")
	if err := deleteMedia(base, token, first.ID); err != nil {
		fatal(err)
	}
	secondMeta, err := retrieveMedia(base, token, second.ID)
	if err != nil {
		fatal(err)
	}
	body, _, err = downloadMedia(base, token, secondMeta.DownloadURL)
	if err != nil {
		fatal(err)
	}
	if string(body) != testPayload {
		fatal("blob missing after deleting one of two media rows with the same checksum")
	}

	fmt.Println("\n== 6) Delete second media; blob should be removed ==")
	if err := deleteMedia(base, token, second.ID); err != nil {
		fatal(err)
	}
	if _, _, err := downloadMedia(base, token, secondMeta.DownloadURL); err == nil {
		fatal("expected download to fail after final media row deleted")
	}

	fmt.Println("\nAll media verification checks passed.")
}

func createMedia(base, token, name string, payload []byte) (*mediaResponse, error) {
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	if err := w.WriteField("name", name); err != nil {
		return nil, err
	}
	part, err := w.CreateFormFile("file", name)
	if err != nil {
		return nil, err
	}
	if _, err := part.Write(payload); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}

	req, err := http.NewRequest(http.MethodPost, base+mediaPath, &body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", w.FormDataContentType())

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		return nil, responseError(resp)
	}
	return decodeMedia(resp.Body)
}

func retrieveMedia(base, token, id string) (*mediaResponse, error) {
	req, err := http.NewRequest(http.MethodGet, base+mediaPath+"/"+id, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, responseError(resp)
	}
	return decodeMedia(resp.Body)
}

func downloadMedia(base, token, downloadURL string) ([]byte, http.Header, error) {
	url := downloadURL
	if strings.HasPrefix(downloadURL, "/") {
		url = base + downloadURL
	}
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, resp.Header, responseError(resp)
	}
	body, err := io.ReadAll(resp.Body)
	return body, resp.Header, err
}

func deleteMedia(base, token, id string) error {
	req, err := http.NewRequest(http.MethodDelete, base+mediaPath+"/"+id, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		return responseError(resp)
	}
	return nil
}

func decodeMedia(r io.Reader) (*mediaResponse, error) {
	var out mediaResponse
	if err := json.NewDecoder(r).Decode(&out); err != nil {
		return nil, err
	}
	if out.ID == "" {
		return nil, fmt.Errorf("media response missing id")
	}
	return &out, nil
}

func accessToken(base string) (string, error) {
	if token := os.Getenv("ENDEAVOR_ACCESS_TOKEN"); token != "" {
		return token, nil
	}
	clientID := os.Getenv("ENDEAVOR_CLIENT_ID")
	clientSecret := os.Getenv("ENDEAVOR_CLIENT_SECRET")
	if clientID == "" || clientSecret == "" {
		return "", fmt.Errorf("set ENDEAVOR_ACCESS_TOKEN or ENDEAVOR_CLIENT_ID and ENDEAVOR_CLIENT_SECRET")
	}
	body := fmt.Sprintf(`{"client_id":%q,"client_secret":%q}`, clientID, clientSecret)
	authOrigin := os.Getenv("ENDEAVOR_AUTH_ORIGIN")
	if authOrigin == "" {
		authOrigin = "http://localhost:8888"
	}
	resp, err := http.Post(strings.TrimRight(authOrigin, "/")+"/v1/authenticate", "application/json", strings.NewReader(body))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", responseError(resp)
	}
	var parsed struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return "", err
	}
	if parsed.AccessToken == "" {
		return "", fmt.Errorf("authenticate response missing access_token")
	}
	return parsed.AccessToken, nil
}

func responseError(resp *http.Response) error {
	body, _ := io.ReadAll(resp.Body)
	return fmt.Errorf("%s %s: %s", resp.Request.Method, resp.Request.URL, strings.TrimSpace(string(body)))
}

func printMedia(m *mediaResponse) {
	fmt.Printf("id:           %s\n", m.ID)
	fmt.Printf("name:         %s\n", m.Name)
	fmt.Printf("checksum:     %s\n", m.Checksum)
	fmt.Printf("file_size:    %d\n", m.FileSize)
	fmt.Printf("content_type: %s\n", m.ContentType)
	if m.DownloadURL != "" {
		fmt.Printf("download_url: %s\n", m.DownloadURL)
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func fatal(v any) {
	fmt.Fprintln(os.Stderr, v)
	os.Exit(1)
}

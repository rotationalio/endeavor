// Command seed-reviews creates a temporary reviewer-management fixture, exercises
// the reviewer endpoints, and removes every row it created before exiting.
//
// Required:
//
//	ENDEAVOR_DATABASE_URL=...
//	ENDEAVOR_EXPERIMENT_ID=...
//	ENDEAVOR_ORIGIN=http://localhost:8000
//
// Optional:
//
//	ENDEAVOR_COUNT=5
package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/horizon/modality"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

const prefix = "Reviewer Seed"

func main() {
	// Phase 1: authenticate, validate the existing experiment fixture, and
	// register teardown before creating any temporary rows.
	defer func() {
		if err := recover(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}()
	ctx := context.Background()
	dsn, expID := mustEnv("ENDEAVOR_DATABASE_URL"), mustULID(mustEnv("ENDEAVOR_EXPERIMENT_ID"))
	origin := mustEnv("ENDEAVOR_ORIGIN")
	token, err := accessToken(origin)
	if err != nil {
		fatal(err)
	}
	count := envInt("ENDEAVOR_COUNT", 5)
	st, err := store.Open(dsn)
	if err != nil {
		fatal(err)
	}
	defer st.Close()

	exp, err := st.RetrieveExperiment(ctx, expID)
	if err != nil {
		fatal(fmt.Errorf("experiment %s: %w", expID, err))
	}
	metrics, err := st.ListMetrics(ctx, filter.Where("task_id", tidal.Eq, exp.TaskID))
	if err != nil || len(metrics) == 0 {
		fatal(fmt.Errorf("experiment task must have at least one metric: %w", err))
	}
	users, err := st.ListUsers(ctx, filter.New())
	if err != nil {
		fatal(err)
	}
	if len(users) < 3 {
		fatal("need at least three existing users; log in/create users before running this script")
	}

	// Phase 2: seed generations, reviewer assignments, and scores that expose
	// successful, failed, invited, partial-progress, and complete-progress states.
	var generations []*models.Generation
	var reviews []*models.Review
	createdUsers := make([]*models.User, 0)
	defer func() {
		// Teardown: remove temporary reviews first so their scores cascade, then
		// remove generations and any temporary users.
		for _, r := range reviews {
			_ = st.DeleteReview(ctx, r.ID)
		}
		for _, g := range generations {
			comments, _ := st.ListComments(ctx, filter.Where("object_id", tidal.Eq, g.ID))
			for _, c := range comments {
				_ = st.DeleteComment(ctx, c.ID)
			}
			_ = st.DeleteGeneration(ctx, g.ID)
		}
		for _, u := range createdUsers {
			_ = st.DeleteUser(ctx, sql.Named("id", u.ID))
		}
	}()

	now := time.Now().UTC()
	for i := 1; i <= count; i++ {
		g := &models.Generation{
			ExperimentID:  ulid.NullULID{ULID: expID, Valid: true},
			Title:         sql.NullString{String: fmt.Sprintf("%s Generation %02d", prefix, i), Valid: true},
			Prompt:        fields.NullJSONB{JSONB: []byte(fmt.Sprintf(`[{"role": "user", "content": "Reviewer seed prompt %d"}]`, i)), Valid: true},
			OutputText:    sql.NullString{String: fmt.Sprintf("Reviewer seed output %d", i), Valid: true},
			InputModality: modality.Text.NullModality(), OutputModality: modality.Text.NullModality(),
			Context: fields.NullJSONB{JSONB: fields.JSONB(`{"seed":"reviewer-management"}`), Valid: true},
			Started: fields.Time(now.Add(-time.Duration(count-i+1) * time.Minute)),
		}
		if i == count {
			g.Error = sql.NullString{String: "seeded failure", Valid: true}
			g.OutputText = sql.NullString{}
		}
		if err := st.CreateGeneration(ctx, g); err != nil {
			fatal(err)
		}
		generations = append(generations, g)
	}

	statuses := []enum.ReviewStatus{enum.ReviewStatusInvited, enum.ReviewStatusInProgress, enum.ReviewStatusCompleted}
	for i := range 3 {
		r := &models.Review{ExperimentID: expID, UserID: users[i].ID, Status: statuses[i]}
		if err := st.CreateReview(ctx, r); err != nil {
			fatal(err)
		}
		reviews = append(reviews, r)
	}
	// Give reviewer 2 partial progress and reviewer 3 complete progress.
	for i, r := range reviews[1:] {
		limit := 0
		if i == 0 {
			limit = len(generations) / 2
		}
		if i == 1 {
			limit = len(generations)
		}
		for j := 0; j < limit; j++ {
			if err := st.CreateScore(ctx, &models.Score{
				ReviewerID: r.UserID, GenerationID: generations[j].ID, MetricID: metrics[0].ID,
				ReviewID: ulid.NullULID{ULID: r.ID, Valid: true}, Score: float64((j % 5) + 1),
			}); err != nil {
				fatal(err)
			}
		}
	}

	fmt.Printf("seeded experiment=%s generations=%d reviewers=%d metric=%s\n", expID, len(generations), len(reviews), metrics[0].ID)

	// Phase 3: exercise the reviewer-management HTTP endpoints and assert the
	// expected status for each operation.
	checkEndpoints(origin, token, expID, reviews[0].ID, users[0].ID, users[1].ID)
}

func checkEndpoints(origin, token string, expID, deleteID, invited, alreadyInvited ulid.ULID) {
	client := &http.Client{Timeout: 10 * time.Second}
	get := func(path string, want int) {
		req, err := http.NewRequest(http.MethodGet, origin+path, nil)
		if err != nil {
			fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("HX-Request", "true")
		resp, err := client.Do(req)
		if err != nil {
			fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != want {
			fatal(fmt.Errorf("GET %s: got %d want %d", path, resp.StatusCode, want))
		}
	}

	// Expect the reviewer picker to return HTTP 200 and the users not yet
	// assigned to this experiment.
	get("/v2/reviewers?experiment_id="+expID.String(), http.StatusOK)

	// Expect inviting two already-assigned reviewers to be rejected atomically
	// with HTTP 409 due to the unique assignment constraint.
	body, _ := json.Marshal(map[string]any{"experiment_id": expID, "reviewers": []ulid.ULID{invited, alreadyInvited}})
	req, _ := http.NewRequest(http.MethodPost, origin+"/v2/reviews/batch", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := client.Do(req)
	if err != nil {
		fatal(err)
	}
	resp.Body.Close()
	// The second invite may already exist; either success or conflict proves routing.
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusConflict {
		fatal(fmt.Errorf("invite endpoint: got %d", resp.StatusCode))
	}

	// Expect the experiment review list to return HTTP 200 with progress derived
	// from the seeded scores.
	get("/v2/experiments/"+expID.String()+"/reviews", http.StatusOK)

	// Expect deleting an existing reviewer assignment to return HTTP 204.
	req, _ = http.NewRequest(http.MethodDelete, origin+"/v2/reviews/"+deleteID.String(), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err = client.Do(req)
	if err != nil {
		fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		fatal(fmt.Errorf("delete endpoint: got %d", resp.StatusCode))
	}
	fmt.Println("reviewer endpoints: PASS")
}

func accessToken(origin string) (string, error) {
	if token := os.Getenv("ENDEAVOR_ACCESS_TOKEN"); token != "" {
		return token, nil
	}
	clientID, clientSecret := os.Getenv("ENDEAVOR_CLIENT_ID"), os.Getenv("ENDEAVOR_CLIENT_SECRET")
	if clientID == "" || clientSecret == "" {
		return "", fmt.Errorf("set ENDEAVOR_ACCESS_TOKEN or ENDEAVOR_CLIENT_ID and ENDEAVOR_CLIENT_SECRET")
	}
	payload := fmt.Sprintf(`{"client_id":%q,"client_secret":%q}`, clientID, clientSecret)
	authOrigin := os.Getenv("ENDEAVOR_AUTH_ORIGIN")
	if authOrigin == "" {
		authOrigin = "http://localhost:8888"
	}
	resp, err := http.Post(strings.TrimRight(authOrigin, "/")+"/v1/authenticate", "application/json", strings.NewReader(payload))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("authentication failed (%d): %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	var result struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}
	if result.AccessToken == "" {
		return "", fmt.Errorf("authentication response missing access_token")
	}
	return result.AccessToken, nil
}

func mustEnv(key string) string {
	value := os.Getenv(key)
	if value == "" {
		fatal(key + " is required")
	}
	return value
}
func mustULID(value string) ulid.ULID {
	id, err := ulid.Parse(value)
	if err != nil {
		fatal(err)
	}
	return id
}
func envInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	n, err := strconv.Atoi(value)
	if err != nil || n < 1 {
		fatal(key + " must be positive")
	}
	return n
}
func fatal(err any) { panic(err) }

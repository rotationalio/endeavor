// Command seed-scores seeds a generation review and exercises the generation
// metrics and feedback endpoints end to end.
//
// Usage:
//
//	ENDEAVOR_DATABASE_URL='postgres://...' \
//	ENDEAVOR_EXPERIMENT_ID='01H...' \
//	go run ./dev/scripts/seed-scores
//
// Optional:
//
//	ENDEAVOR_USER_ID='01H...'   # defaults to first user in DB
//	ENDEAVOR_COUNT=5            # number of generations (default 5)
package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/evaluation/scoring"
	"go.rtnl.ai/endeavor/pkg/horizon/modality"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

const titlePrefix = "Dev Seed Score"

func main() {
	defer func() {
		if err := recover(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}()
	run()
}

func run() {
	dsn := mustEnv("ENDEAVOR_DATABASE_URL")
	expID := mustParseULID(mustEnv("ENDEAVOR_EXPERIMENT_ID"))
	count := envInt("ENDEAVOR_COUNT", 5)

	st, err := store.Open(dsn)
	if err != nil {
		fatal(err)
	}
	defer st.Close()

	ctx := context.Background()

	exp, err := st.RetrieveExperiment(ctx, expID)
	if err != nil {
		fatal(fmt.Errorf("experiment %s: %w", expID, err))
	}
	metrics, err := st.ListMetrics(ctx, filter.Where("task_id", tidal.Eq, exp.TaskID))
	if err != nil {
		fatal(err)
	}
	metric := firstHumanMetric(metrics)
	if metric == nil {
		fatal("experiment task must have at least one non-system metric")
	}

	userID, err := resolveUserID(ctx, st)
	if err != nil {
		fatal(err)
	}

	base := os.Getenv("ENDEAVOR_ORIGIN")
	if base == "" {
		base = "http://localhost:8000"
	}
	token, err := accessToken(base)
	if err != nil {
		fatal(err)
	}

	now := time.Now().UTC()
	var genIDs []ulid.ULID
	var commentIDs []ulid.ULID
	var reviewID ulid.ULID
	defer func() {
		if !reviewID.IsZero() {
			_ = st.DeleteReview(ctx, reviewID)
		}
		for i := len(commentIDs) - 1; i >= 0; i-- {
			_ = st.DeleteComment(ctx, commentIDs[i])
		}
		for i := len(genIDs) - 1; i >= 0; i-- {
			_ = st.DeleteGeneration(ctx, genIDs[i])
		}
	}()

	for i := 1; i <= count; i++ {
		g := &models.Generation{
			ExperimentID:   ulid.NullULID{ULID: expID, Valid: true},
			Title:          sql.NullString{String: fmt.Sprintf("%s %02d", titlePrefix, i), Valid: true},
			Prompt:         fields.NullJSONB{JSONB: []byte(fmt.Sprintf(`[{"role": "user", "content": "Seed prompt %d: summarize this test case."}]`, i)), Valid: true},
			OutputText:     sql.NullString{String: fmt.Sprintf("Seed output %d — lorem ipsum for UI partials.", i), Valid: true},
			InputModality:  modality.Text.NullModality(),
			OutputModality: modality.Text.NullModality(),
			Context:        fields.NullJSONB{JSONB: fields.JSONB(`{"seed":true,"source":"seed-scores"}`), Valid: true},
			Started:        fields.Time(now.Add(-time.Duration(count-i+1) * time.Minute)),
			Latency:        sql.NullInt64{Int64: int64(200 + i*37), Valid: true},
			InputTokens:    sql.NullInt64{Int64: int64(40 + i), Valid: true},
			OutputTokens:   sql.NullInt64{Int64: int64(80 + i*2), Valid: true},
			TotalTokens:    sql.NullInt64{Int64: int64(120 + i*3), Valid: true},
			APICost:        sql.NullFloat64{Float64: 0.001 * float64(i), Valid: true},
		}
		// Leave Error unset for "successful" rows; set one failed row for variety.
		if i == count {
			g.Error = sql.NullString{String: "seeded failure for error-state UI", Valid: true}
			g.OutputText = sql.NullString{}
		}

		if err := st.CreateGeneration(ctx, g); err != nil {
			fatal(err)
		}
		genIDs = append(genIDs, g.ID)
	}

	// Experiment-level comment + one reply.
	parent := &models.Comment{
		ObjectID:   expID,
		ObjectType: enum.ContentTypeExperiment,
		UserID:     userID,
		Content:    "Seeded experiment comment — useful while `/v2/experiments/:id/comments` is still disabled.",
	}
	if err := st.CreateComment(ctx, parent); err != nil {
		fatal(err)
	}
	commentIDs = append(commentIDs, parent.ID)
	reply := &models.Comment{
		ObjectID:   expID,
		ObjectType: enum.ContentTypeExperiment,
		UserID:     userID,
		Content:    "Seeded reply to the experiment comment.",
		ReplyTo:    ulid.NullULID{ULID: parent.ID, Valid: true},
	}
	if err := st.CreateComment(ctx, reply); err != nil {
		fatal(err)
	}
	commentIDs = append(commentIDs, reply.ID)

	// Per-generation comments.
	for i, id := range genIDs {
		c := &models.Comment{
			ObjectID:   id,
			ObjectType: enum.ContentTypeGeneration,
			UserID:     userID,
			Content:    fmt.Sprintf("Seeded feedback on generation %02d.", i+1),
		}
		if err := st.CreateComment(ctx, c); err != nil {
			fatal(err)
		}
		commentIDs = append(commentIDs, c.ID)
	}

	// Reviews: unique (experiment_id, user_id). Use one status variety if multiple users exist.
	reviews, err := st.ListReviews(ctx, filter.Where("experiment_id", tidal.Eq, expID).And("user_id", tidal.Eq, userID))
	if err != nil {
		fatal(err)
	}
	if len(reviews) > 0 {
		fatal(fmt.Sprintf("user %s already has a review assignment for experiment %s; refusing to modify pre-existing data", userID, expID))
	}
	review := &models.Review{
		ExperimentID: expID,
		UserID:       userID,
		Status:       enum.ReviewStatusInProgress,
	}
	if err := st.CreateReview(ctx, review); err != nil {
		fatal(err)
	}
	reviewID = review.ID

	fmt.Println("Seeded score fixture:")
	fmt.Printf("  experiment: %s\n", expID)
	fmt.Printf("  user:       %s\n", userID)
	fmt.Printf("  metric:     %s (%s)\n", metric.ID, metric.Scoring)
	fmt.Printf("  generations: %d\n", len(genIDs))
	for _, id := range genIDs {
		fmt.Printf("    %s\n", id)
	}
	fmt.Printf("  review:     %s (%s)\n", review.ID, review.Status)
	fmt.Println()
	if err := exerciseFeedback(base, token, genIDs[0], metric); err != nil {
		fatal(err)
	}
	fmt.Println("generation metrics and feedback endpoints: PASS")
}

func firstHumanMetric(metrics []*models.Metric) *models.Metric {
	for _, metric := range metrics {
		if metric != nil && !metric.System {
			return metric
		}
	}
	return nil
}

func validScore(metric *models.Metric) (float64, error) {
	if len(metric.Options) > 0 {
		return metric.Options[0].Value, nil
	}
	switch metric.Scoring {
	case scoring.Boolean:
		return 1, nil
	case scoring.ThreePointLikert, scoring.FivePointLikert:
		return 0, nil
	case scoring.Numeric:
		return metric.MinScore, nil
	default:
		return 0, fmt.Errorf("metric %s has no usable default score", metric.ID)
	}
}

func invalidScore(metric *models.Metric, valid float64) (float64, bool) {
	if len(metric.Options) > 0 {
		return valid + 1, true
	}
	switch metric.Scoring {
	case scoring.Boolean:
		return 2, true
	case scoring.ThreePointLikert:
		return 2, true
	case scoring.FivePointLikert:
		return 3, true
	case scoring.Numeric:
		if metric.MaxScore != 0 {
			return metric.MaxScore + 1, true
		}
		if metric.Step > 0 {
			return valid + metric.Step/2, true
		}
		if metric.MinScore != 0 {
			return metric.MinScore - 1, true
		}
		return 0, false
	default:
		return valid + 1, true
	}
}

func exerciseFeedback(origin, token string, generationID ulid.ULID, metric *models.Metric) error {
	client := &http.Client{Timeout: 10 * time.Second}
	metricsURL := fmt.Sprintf("%s/v2/generations/%s/metrics", origin, generationID)

	var before struct {
		Metrics []struct {
			ID string `json:"id"`
		} `json:"metrics"`
	}
	if err := requestJSON(client, token, http.MethodGet, metricsURL, nil, http.StatusOK, &before); err != nil {
		return fmt.Errorf("list generation metrics: %w", err)
	}
	found := false
	for _, item := range before.Metrics {
		if item.ID == metric.ID.String() {
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("metrics response did not include metric %s", metric.ID)
	}

	score, err := validScore(metric)
	if err != nil {
		return err
	}
	body := map[string]any{
		"generation_id": generationID,
		"scores":        map[string]float64{metric.ID.String(): score},
	}
	var feedback struct {
		Success   bool               `json:"success"`
		Completed int64              `json:"completed"`
		Total     int64              `json:"total"`
		Scores    map[string]float64 `json:"scores"`
	}
	if err := requestJSON(client, token, http.MethodPost,
		fmt.Sprintf("%s/v2/generations/%s/feedback", origin, generationID),
		body, http.StatusOK, &feedback); err != nil {
		return fmt.Errorf("submit valid generation feedback: %w", err)
	}
	if !feedback.Success || feedback.Scores[metric.ID.String()] != score {
		return fmt.Errorf("feedback response did not contain the submitted score")
	}
	if feedback.Total < 1 || feedback.Completed < 1 {
		return fmt.Errorf("feedback response reported invalid progress: %d/%d", feedback.Completed, feedback.Total)
	}

	var after struct {
		Metrics []struct {
			ID    string   `json:"id"`
			Value *float64 `json:"value"`
		} `json:"metrics"`
	}
	if err := requestJSON(client, token, http.MethodGet, metricsURL, nil, http.StatusOK, &after); err != nil {
		return fmt.Errorf("list metrics after feedback: %w", err)
	}
	for _, item := range after.Metrics {
		if item.ID == metric.ID.String() {
			if item.Value == nil || *item.Value != score {
				return fmt.Errorf("metrics response did not reflect submitted score")
			}
			break
		}
	}

	invalidValue, hasInvalidValue := invalidScore(metric, score)
	invalidScores := map[string]float64{metric.ID.String(): invalidValue}
	if !hasInvalidValue {
		invalidScores = map[string]float64{ulid.Make().String(): score}
	}
	invalidBody := map[string]any{"scores": invalidScores}
	if err := requestJSON(client, token, http.MethodPost,
		fmt.Sprintf("%s/v2/generations/%s/feedback", origin, generationID),
		invalidBody, http.StatusUnprocessableEntity, nil); err != nil {
		return fmt.Errorf("submit invalid generation feedback: %w", err)
	}
	return nil
}

func requestJSON(client *http.Client, token, method, url string, payload any, status int, result any) error {
	var body io.Reader
	if payload != nil {
		data, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		body = bytes.NewReader(data)
	}
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode != status {
		return fmt.Errorf("got HTTP %d, want %d: %s", resp.StatusCode, status, strings.TrimSpace(string(data)))
	}
	if result != nil && len(data) > 0 {
		if err := json.Unmarshal(data, result); err != nil {
			return err
		}
	}
	return nil
}

// accessToken obtains an API credential using a supplied bearer token or Quarterdeck's authentication endpoints.
func accessToken(origin string) (string, error) {
	if token := os.Getenv("ENDEAVOR_ACCESS_TOKEN"); token != "" {
		return token, nil
	}
	if email, password := os.Getenv("ENDEAVOR_USER_EMAIL"), os.Getenv("ENDEAVOR_USER_PASSWORD"); email != "" && password != "" {
		authOrigin := os.Getenv("ENDEAVOR_AUTH_ORIGIN")
		if authOrigin == "" {
			authOrigin = "http://localhost:8888"
		}
		browserOrigin, err := url.Parse(origin)
		if err != nil || (browserOrigin.Scheme != "http" && browserOrigin.Scheme != "https") || browserOrigin.Host == "" {
			return "", fmt.Errorf("invalid browser origin %q", origin)
		}
		browserOriginValue := browserOrigin.Scheme + "://" + browserOrigin.Host
		client := &http.Client{}
		payload := fmt.Sprintf(`{"email":%q,"password":%q,"auto_logout":true}`, email, password)
		req, err := http.NewRequest(http.MethodPost, strings.TrimRight(authOrigin, "/")+"/v1/login", strings.NewReader(payload))
		if err != nil {
			return "", err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", browserOriginValue)
		resp, err := client.Do(req)
		if err != nil {
			return "", err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			return "", fmt.Errorf("user authentication failed (%d): %s", resp.StatusCode, strings.TrimSpace(string(body)))
		}
		var result struct {
			AccessToken string `json:"access_token"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
			return "", err
		}
		if result.AccessToken == "" {
			return "", fmt.Errorf("user authentication response missing access_token")
		}
		return result.AccessToken, nil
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
	browserOrigin, err := url.Parse(origin)
	if err != nil || (browserOrigin.Scheme != "http" && browserOrigin.Scheme != "https") || browserOrigin.Host == "" {
		return "", fmt.Errorf("invalid browser origin %q", origin)
	}
	req, err := http.NewRequest(http.MethodPost, strings.TrimRight(authOrigin, "/")+"/v1/authenticate", strings.NewReader(payload))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", browserOrigin.Scheme+"://"+browserOrigin.Host)
	resp, err := http.DefaultClient.Do(req)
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

func resolveUserID(ctx context.Context, st *store.Store) (ulid.ULID, error) {
	if raw := os.Getenv("ENDEAVOR_USER_ID"); raw != "" {
		return parseULID(raw)
	}
	filterArg := filter.New()
	if email := os.Getenv("ENDEAVOR_USER_EMAIL"); email != "" {
		filterArg = filterArg.Where("email", filter.Eq, email)
	}
	users, err := st.ListUsers(ctx, filterArg)
	if err != nil {
		return ulid.ULID{}, err
	}
	if len(users) == 0 {
		return ulid.ULID{}, fmt.Errorf("no users in DB; set ENDEAVOR_USER_ID or log in once to create a user")
	}
	return users[0].ID, nil
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		fatal(fmt.Sprintf("%s is required", key))
	}
	return v
}

func envInt(key string, def int) int {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 {
		fatal(fmt.Sprintf("%s must be a positive integer", key))
	}
	return n
}

func mustParseULID(s string) ulid.ULID {
	id, err := parseULID(s)
	if err != nil {
		fatal(err)
	}
	return id
}

func parseULID(s string) (ulid.ULID, error) {
	id, err := ulid.Parse(s)
	if err != nil {
		return ulid.ULID{}, fmt.Errorf("invalid ULID %q: %w", s, err)
	}
	return id, nil
}

func fatal(v any) {
	panic(v)
}

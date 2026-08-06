// Command seed-experiment-generations inserts generations, comments, and reviews
// for local UI/partial testing. There is no APIv2 create path for these yet.
//
// Usage:
//
//	ENDEAVOR_DATABASE_URL='postgres://...' \
//	ENDEAVOR_EXPERIMENT_ID='01H...' \
//	go run ./dev/scripts/seed-experiment-generations
//
// Optional:
//
//	ENDEAVOR_USER_ID='01H...'   # defaults to first user in DB
//	ENDEAVOR_COUNT=5            # number of generations (default 5)
package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strconv"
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

const titlePrefix = "Dev Seed Generation"

func main() {
	dsn := mustEnv("ENDEAVOR_DATABASE_URL")
	expID := mustParseULID(mustEnv("ENDEAVOR_EXPERIMENT_ID"))
	count := envInt("ENDEAVOR_COUNT", 5)

	st, err := store.Open(dsn)
	if err != nil {
		fatal(err)
	}
	defer st.Close()

	ctx := context.Background()

	if _, err := st.RetrieveExperiment(ctx, expID); err != nil {
		fatal(fmt.Errorf("experiment %s: %w", expID, err))
	}

	userID, err := resolveUserID(ctx, st)
	if err != nil {
		fatal(err)
	}

	// Idempotent: drop prior seed generations for this experiment (and cascade
	// generation_media / scores). Comments are not FK-cascaded from generations.
	if err := clearPriorSeed(ctx, st, expID, userID); err != nil {
		fatal(err)
	}

	now := time.Now().UTC()
	var genIDs []ulid.ULID

	for i := 1; i <= count; i++ {
		g := &models.Generation{
			ExperimentID:   ulid.NullULID{ULID: expID, Valid: true},
			Title:          sql.NullString{String: fmt.Sprintf("%s %02d", titlePrefix, i), Valid: true},
			Prompt:         fields.NullJSONB{JSONB: []byte(fmt.Sprintf(`[{"role": "user", "content": "Seed prompt %d: summarize this test case."}]`, i)), Valid: true},
			OutputText:     sql.NullString{String: fmt.Sprintf("Seed output %d — lorem ipsum for UI partials.", i), Valid: true},
			InputModality:  modality.Text.NullModality(),
			OutputModality: modality.Text.NullModality(),
			Context:        fields.NullJSONB{JSONB: fields.JSONB(`{"seed":true,"source":"seed-experiment-generations"}`), Valid: true},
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
	}

	// Reviews: unique (experiment_id, user_id). Use one status variety if multiple users exist.
	review := &models.Review{
		ExperimentID: expID,
		UserID:       userID,
		Status:       enum.ReviewStatusInProgress,
	}
	if err := st.CreateReview(ctx, review); err != nil {
		fatal(err)
	}

	base := os.Getenv("ENDEAVOR_ORIGIN")
	if base == "" {
		base = "http://localhost:8000"
	}

	fmt.Println("Seeded experiment generations / comments / reviews:")
	fmt.Printf("  experiment: %s\n", expID)
	fmt.Printf("  user:       %s\n", userID)
	fmt.Printf("  generations: %d\n", len(genIDs))
	for _, id := range genIDs {
		fmt.Printf("    %s\n", id)
	}
	fmt.Printf("  review:     %s (%s)\n", review.ID, review.Status)
	fmt.Println()
	fmt.Println("Note: ListExperimentGenerations is still a stub — experiment page")
	fmt.Println("partials will stay empty until that handler reads the store.")
	fmt.Println()
	fmt.Println("Verify via API:")
	fmt.Printf("  GET %s/v2/generations?experiment_id=%s\n", base, expID)
	if len(genIDs) > 0 {
		fmt.Printf("  GET %s/v2/generations/%s\n", base, genIDs[0])
		fmt.Printf("  studio: %s/generations/%s\n", base, genIDs[0])
	}
}

func clearPriorSeed(ctx context.Context, st *store.Store, expID, userID ulid.ULID) error {
	gens, err := st.ListGenerations(ctx, filter.Where("experiment_id", tidal.Eq, expID).And("title", tidal.Like, titlePrefix+"%"))
	if err != nil {
		return err
	}
	for _, g := range gens {
		comments, err := st.ListComments(ctx, filter.Where("object_id", tidal.Eq, g.ID).And("object_type", tidal.Eq, enum.ContentTypeGeneration.String()))
		if err != nil {
			return err
		}
		for _, c := range comments {
			if err := st.DeleteComment(ctx, c.ID); err != nil {
				return err
			}
		}
		if err := st.DeleteGeneration(ctx, g.ID); err != nil {
			return err
		}
	}

	// Experiment comments with seed marker text.
	expComments, err := st.ListComments(ctx, filter.Where("object_id", tidal.Eq, expID).And("object_type", tidal.Eq, enum.ContentTypeExperiment.String()))
	if err != nil {
		return err
	}
	for _, c := range expComments {
		if len(c.Content) >= 7 && c.Content[:7] == "Seeded " {
			_ = st.DeleteComment(ctx, c.ID) // replies cascade via reply_to FK
		}
	}

	reviews, err := st.ListReviews(ctx, filter.Where("experiment_id", tidal.Eq, expID).And("user_id", tidal.Eq, userID))
	if err != nil {
		return err
	}
	for _, r := range reviews {
		if err := st.DeleteReview(ctx, r.ID); err != nil {
			return err
		}
	}
	return nil
}

func resolveUserID(ctx context.Context, st *store.Store) (ulid.ULID, error) {
	if raw := os.Getenv("ENDEAVOR_USER_ID"); raw != "" {
		return parseULID(raw)
	}
	users, err := st.ListUsers(ctx, nil)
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
	fmt.Fprintln(os.Stderr, v)
	os.Exit(1)
}

// Package store_test contains generation-metrics database benchmarks and generator tests.
//
// Run the combined aggregation benchmark on all configured datasets (100k variants and 1m)
// with PostgreSQL connection settings for the maintenance database `postgres`:
//
//	go test ./pkg/store -run '^$' -bench '^BenchmarkGenerationMetricsCombined$' -benchtime=10x -v
//
// Compare the combined query with and without the `started` index on 100k rows (100 runs each):
//
//	go test ./pkg/store -run '^$' -bench '^BenchmarkGenerationMetricsCombined$/^100k(_with_index)?$' -benchtime=100x -count=1 -v
//
// Run the broader set of generated SQL cases with:
//
//	go test ./pkg/store -run '^$' -bench '^BenchmarkGenerationMetricsSQL$' -benchtime=1x -v
//
// Compare selected 100k totals and hourly-by-release queries with and without the `started` index:
//
//	go test ./pkg/store -run '^$' -bench '^BenchmarkGenerationMetricsSQL$/^100k(_with_index)?$/^(last_(90|30|15|7)_days_(totals_by_all|hourly_totals_by_release))$' -benchtime=100x -count=1 -v
//
// Repeat all benchmark cases five times with `-count=5`:
//
//	go test ./pkg/store -run '^$' -bench '^BenchmarkGenerationMetricsSQL$' -benchtime=1x -count=5 -v
//
// Each dataset case creates and drops its own disposable database. The current configs
// include indexed and unindexed 100,000-row fixed-seed cases, a random-seed case, and a
// 1-million-row case. Setup time and matching generation counts are reported separately.
// Results include matched generations and returned rows per operation. Most metric queries
// use a 30-day lookback; two representative queries also compare 90-, 15-, and 7-day ranges.
// Edit the slice, window, share, and lookback lists below to customize the generated query
// cases.
//
// Run the small generator correctness test with:
//
//	go test ./pkg/store -run '^TestGenerateMetricsData$' -count=1 -v
package store_test

import (
	"context"
	"fmt"
	"math"
	"math/rand"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/store/postgres"
	"go.rtnl.ai/horizon/modality"
	"go.rtnl.ai/tidal"
	tsuit "go.rtnl.ai/tidal/suite"
	"go.rtnl.ai/ulid"
)

// generationMetricsCombinedSQL is a single, deliberately handwritten query for a
// daily metrics report. It emits every calendar day in the range, including empty days,
// so the ROWS-based rolling windows represent calendar days. The 1-day window is the
// current day; the 7-day window is the current day plus six preceding days. Window
// changes compare each value with the same window one day earlier.
const generationMetricsCombinedSQL = `
	WITH
	-- Aggregate the stored metrics once per day across the requested time range.
	daily AS (
	    SELECT
	        g.started::date AS day,
	        COUNT(*) AS generations,
	        COUNT(*) FILTER (WHERE g.error IS NOT NULL) AS errors,
	        SUM(g.invocations) AS invocations,
	        AVG(g.invocations) AS avg_invocations,
	        MIN(g.invocations) AS min_invocations,
	        MAX(g.invocations) AS max_invocations,
	        SUM(g.tool_calls) AS tool_calls,
	        AVG(g.tool_calls) AS avg_tool_calls,
	        MIN(g.tool_calls) AS min_tool_calls,
	        MAX(g.tool_calls) AS max_tool_calls,
	        SUM(g.input_tokens) AS input_tokens,
	        AVG(g.input_tokens) AS avg_input_tokens,
	        MIN(g.input_tokens) AS min_input_tokens,
	        MAX(g.input_tokens) AS max_input_tokens,
	        SUM(g.output_tokens) AS output_tokens,
	        AVG(g.output_tokens) AS avg_output_tokens,
	        MIN(g.output_tokens) AS min_output_tokens,
	        MAX(g.output_tokens) AS max_output_tokens,
	        SUM(g.total_tokens) AS total_tokens,
	        AVG(g.total_tokens) AS avg_total_tokens,
	        MIN(g.total_tokens) AS min_total_tokens,
	        MAX(g.total_tokens) AS max_total_tokens,
	        SUM(g.latency::double precision / 1000000000.0) AS latency_seconds,
	        AVG(g.latency::double precision / 1000000000.0) AS avg_latency_seconds,
	        MIN(g.latency::double precision / 1000000000.0) AS min_latency_seconds,
	        MAX(g.latency::double precision / 1000000000.0) AS max_latency_seconds,
	        SUM(g.api_cost) AS api_cost,
	        AVG(g.api_cost) AS avg_api_cost,
	        MIN(g.api_cost) AS min_api_cost,
	        MAX(g.api_cost) AS max_api_cost,
	        SUM(g.energy_cost) AS energy_cost,
	        AVG(g.energy_cost) AS avg_energy_cost,
	        MIN(g.energy_cost) AS min_energy_cost,
	        MAX(g.energy_cost) AS max_energy_cost,
	        SUM(LENGTH(g.output_text)) AS output_length,
	        AVG(LENGTH(g.output_text)) AS avg_output_length,
	        MIN(LENGTH(g.output_text)) AS min_output_length,
	        MAX(LENGTH(g.output_text)) AS max_output_length
	    FROM generations g
	    WHERE g.started >= $1 AND g.started < $2
	    GROUP BY g.started::date
	),
	-- Build a dense date series so empty dates still occupy a row in each window.
	calendar AS (
	    SELECT day::date AS day
	    FROM generate_series($1::date, ($2::date - INTERVAL '1 day')::date, INTERVAL '1 day') AS days(day)
	),
	-- Treat missing-day sums as zero; averages and min/max stay NULL without data.
	filled AS (
	    SELECT
	        c.day,
	        COALESCE(d.generations, 0) AS generations,
	        COALESCE(d.errors, 0) AS errors,
	        COALESCE(d.invocations, 0) AS invocations,
	        d.avg_invocations, d.min_invocations, d.max_invocations,
	        COALESCE(d.tool_calls, 0) AS tool_calls,
	        d.avg_tool_calls, d.min_tool_calls, d.max_tool_calls,
	        COALESCE(d.input_tokens, 0) AS input_tokens,
	        d.avg_input_tokens, d.min_input_tokens, d.max_input_tokens,
	        COALESCE(d.output_tokens, 0) AS output_tokens,
	        d.avg_output_tokens, d.min_output_tokens, d.max_output_tokens,
	        COALESCE(d.total_tokens, 0) AS total_tokens,
	        d.avg_total_tokens, d.min_total_tokens, d.max_total_tokens,
	        COALESCE(d.latency_seconds, 0) AS latency_seconds,
	        d.avg_latency_seconds, d.min_latency_seconds, d.max_latency_seconds,
	        COALESCE(d.api_cost, 0) AS api_cost,
	        d.avg_api_cost, d.min_api_cost, d.max_api_cost,
	        COALESCE(d.energy_cost, 0) AS energy_cost,
	        d.avg_energy_cost, d.min_energy_cost, d.max_energy_cost,
	        COALESCE(d.output_length, 0) AS output_length,
	        d.avg_output_length, d.min_output_length, d.max_output_length
	    FROM calendar c
	    LEFT JOIN daily d ON d.day = c.day
	),
	-- Calculate trailing token totals and error rates, plus generation and cost trends.
	rolling AS (
	    SELECT
	        filled.*,
	        SUM(input_tokens) OVER day_window AS input_tokens_1d,
	        SUM(input_tokens) OVER week_window AS input_tokens_7d,
	        SUM(output_tokens) OVER day_window AS output_tokens_1d,
	        SUM(output_tokens) OVER week_window AS output_tokens_7d,
	        (SUM(errors) OVER day_window)::numeric / NULLIF(SUM(generations) OVER day_window, 0) AS error_rate_1d,
	        (SUM(errors) OVER week_window)::numeric / NULLIF(SUM(generations) OVER week_window, 0) AS error_rate_7d,
	        SUM(generations) OVER week_window AS generations_7d,
	        SUM(api_cost) OVER week_window AS api_cost_7d
	    FROM filled
	    WINDOW
	        day_window AS (ORDER BY day ROWS BETWEEN CURRENT ROW AND CURRENT ROW),
	        week_window AS (ORDER BY day ROWS BETWEEN 6 PRECEDING AND CURRENT ROW)
	),
	-- LAG supplies yesterday's corresponding window for the change calculations below.
	previous AS (
	    SELECT
	        rolling.*,
	        LAG(input_tokens_1d) OVER (ORDER BY day) AS prev_input_tokens_1d,
	        LAG(input_tokens_7d) OVER (ORDER BY day) AS prev_input_tokens_7d,
	        LAG(output_tokens_1d) OVER (ORDER BY day) AS prev_output_tokens_1d,
	        LAG(output_tokens_7d) OVER (ORDER BY day) AS prev_output_tokens_7d,
	        LAG(error_rate_1d) OVER (ORDER BY day) AS prev_error_rate_1d,
	        LAG(error_rate_7d) OVER (ORDER BY day) AS prev_error_rate_7d,
	        LAG(generations_7d) OVER (ORDER BY day) AS prev_generations_7d,
	        LAG(api_cost_7d) OVER (ORDER BY day) AS prev_api_cost_7d
	    FROM rolling
	)
	SELECT
	    day,
	    generations, errors,
	    invocations, avg_invocations, min_invocations, max_invocations,
	    tool_calls, avg_tool_calls, min_tool_calls, max_tool_calls,
	    input_tokens, avg_input_tokens, min_input_tokens, max_input_tokens,
	    output_tokens, avg_output_tokens, min_output_tokens, max_output_tokens,
	    total_tokens, avg_total_tokens, min_total_tokens, max_total_tokens,
	    latency_seconds, avg_latency_seconds, min_latency_seconds, max_latency_seconds,
	    api_cost, avg_api_cost, min_api_cost, max_api_cost,
	    energy_cost, avg_energy_cost, min_energy_cost, max_energy_cost,
	    output_length, avg_output_length, min_output_length, max_output_length,
	    input_tokens_1d,
	    input_tokens_1d - prev_input_tokens_1d AS input_tokens_1d_change,
	    100.0 * (input_tokens_1d - prev_input_tokens_1d) / NULLIF(prev_input_tokens_1d, 0) AS input_tokens_1d_change_pct,
	    input_tokens_7d,
	    input_tokens_7d - prev_input_tokens_7d AS input_tokens_7d_change,
	    100.0 * (input_tokens_7d - prev_input_tokens_7d) / NULLIF(prev_input_tokens_7d, 0) AS input_tokens_7d_change_pct,
	    output_tokens_1d,
	    output_tokens_1d - prev_output_tokens_1d AS output_tokens_1d_change,
	    100.0 * (output_tokens_1d - prev_output_tokens_1d) / NULLIF(prev_output_tokens_1d, 0) AS output_tokens_1d_change_pct,
	    output_tokens_7d,
	    output_tokens_7d - prev_output_tokens_7d AS output_tokens_7d_change,
	    100.0 * (output_tokens_7d - prev_output_tokens_7d) / NULLIF(prev_output_tokens_7d, 0) AS output_tokens_7d_change_pct,
	    error_rate_1d,
	    100.0 * (error_rate_1d - prev_error_rate_1d) AS error_rate_1d_change_percentage_points,
	    error_rate_7d,
	    100.0 * (error_rate_7d - prev_error_rate_7d) AS error_rate_7d_change_percentage_points,
	    generations_7d,
	    generations_7d - prev_generations_7d AS generations_7d_change,
	    api_cost_7d,
	    api_cost_7d - prev_api_cost_7d AS api_cost_7d_change
	FROM previous
	ORDER BY day
	`

// BenchmarkGenerationMetricsCombined runs one handwritten multi-metric query against
// the same dataset configurations as BenchmarkGenerationMetricsSQL. Database creation,
// migration, seeding, and ANALYZE are setup and are not included in query timings.
func BenchmarkGenerationMetricsCombined(b *testing.B) {
	configs := []struct {
		name string
		cfg  generationMetricsConfig
	}{
		{"100k", oneHundredThousandGenerations()},
		{"100k_with_index", oneHundredThousandGenerationsWithIndex()},
		{"100k_random_seed", oneHundredThousandGenerationsRandomSeed()},
		{"1m", oneMillionGenerations()},
	}

	for _, dataset := range configs {
		b.Run(dataset.name, func(b *testing.B) {
			b.StopTimer()
			ctx := context.Background()
			setupStarted := time.Now()
			db, cleanup := openMetricsTestDB(b, ctx)
			defer cleanup()
			if err := generateMetricsData(ctx, db, dataset.cfg); err != nil {
				b.Fatalf("generate benchmark data: %v", err)
			}
			if dataset.cfg.IndexStarted {
				if _, err := db.ExecContext(ctx, "CREATE INDEX generations_started_idx ON generations (started)"); err != nil {
					b.Fatalf("create started index: %v", err)
				}
			}
			if _, err := db.ExecContext(ctx, "ANALYZE generations"); err != nil {
				b.Fatalf("analyze generations: %v", err)
			}
			matched, err := countGenerationsByWindow(ctx, db, dataset.cfg.StartedTo)
			if err != nil {
				b.Fatalf("count benchmark generations: %v", err)
			}
			b.Logf("fixture seed: %d; matched generations: %d; database setup took %s", dataset.cfg.Seed, matched[0], time.Since(setupStarted))

			args := []any{dataset.cfg.StartedFrom, dataset.cfg.StartedTo}
			b.ReportAllocs()
			b.ResetTimer()
			b.StartTimer()
			var resultRows int64
			for range b.N {
				rows, err := runMetricsQuery(ctx, db, generationMetricsCombinedSQL, args)
				if err != nil {
					b.Fatalf("run combined generation metrics query: %v", err)
				}
				resultRows += rows
			}
			b.StopTimer()
			b.ReportMetric(b.Elapsed().Seconds()/float64(b.N), "sec/op")
			b.ReportMetric(float64(matched[0]), "generations")
			b.ReportMetric(float64(resultRows)/float64(b.N), "rows/op")
		})
	}
}

const generationInsertBatchSize = 500

type metricsBenchmarkQuery struct {
	name               string
	dayLimit           int
	matchedGenerations int64
	sql                string
	args               []any
}

type metricSlice struct {
	name       string
	expression string
}

// Edit this list to choose which dimensions the metric query templates benchmark.
var generationMetricSlices = []metricSlice{
	{name: "all"},
	{name: "agent", expression: "a.id"},
	{name: "task", expression: "t.id"},
	{name: "experiment", expression: "g.experiment_id"},
	{name: "release", expression: "g.release_id"},
	{name: "provider", expression: "COALESCE(r.provider_id, experiment_model.provider_id)"},
	{name: "environment", expression: "r.environment_id"},
	{name: "input_modality", expression: "g.input_modality"},
	{name: "output_modality", expression: "g.output_modality"},
}

// Edit these lists to choose the default range and sample lookbacks.
const generationMetricDefaultLookbackDays = 30

var generationMetricLookbackDays = []int{90, 30, 15, 7}

var generationMetricWindows = []struct {
	name string
	unit string
}{
	{name: "hourly", unit: "hour"},
	{name: "daily", unit: "day"},
	{name: "weekly", unit: "week"},
	{name: "monthly", unit: "month"},
}

var generationMetricLookbackExamples = []struct {
	name   string
	slice  metricSlice
	window string
}{
	{name: "totals_by_all", slice: metricSlice{name: "all"}},
	{name: "hourly_totals_by_release", slice: metricSlice{name: "release", expression: "g.release_id"}, window: "hour"},
}

// Shares are each slice's contribution to the total within the selected date range.
var generationShareMetrics = []struct {
	name       string
	expression string
}{
	{name: "generations", expression: "COUNT(*)"},
	{name: "errors", expression: "COUNT(*) FILTER (WHERE g.error IS NOT NULL)"},
	{name: "input_tokens", expression: "SUM(g.input_tokens)"},
	{name: "output_tokens", expression: "SUM(g.output_tokens)"},
	{name: "total_tokens", expression: "SUM(g.total_tokens)"},
	{name: "invocations", expression: "SUM(g.invocations)"},
	{name: "tool_calls", expression: "SUM(g.tool_calls)"},
	{name: "latency_seconds", expression: "SUM(g.latency::double precision / 1000000000.0)"},
	{name: "api_cost", expression: "SUM(g.api_cost)"},
	{name: "energy_cost", expression: "SUM(g.energy_cost)"},
}

const generationMetricsFrom = `
FROM generations g
LEFT JOIN releases r ON r.id = g.release_id
LEFT JOIN experiments e ON e.id = g.experiment_id
LEFT JOIN tasks t ON t.id = COALESCE(r.task_id, e.task_id)
LEFT JOIN agents a ON a.id = t.agent_id
LEFT JOIN models experiment_model ON experiment_model.id = e.model_id
`

const generationMetricsTotals = `
COUNT(*) AS generations,
COUNT(*) FILTER (WHERE g.error IS NOT NULL) AS errors,
COALESCE(SUM(g.invocations), 0) AS invocations,
AVG(g.invocations) AS avg_invocations,
MIN(g.invocations) AS min_invocations,
MAX(g.invocations) AS max_invocations,
COALESCE(SUM(g.tool_calls), 0) AS tool_calls,
AVG(g.tool_calls) AS avg_tool_calls,
MIN(g.tool_calls) AS min_tool_calls,
MAX(g.tool_calls) AS max_tool_calls,
COALESCE(SUM(g.input_tokens), 0) AS input_tokens,
AVG(g.input_tokens) AS avg_input_tokens,
MIN(g.input_tokens) AS min_input_tokens,
MAX(g.input_tokens) AS max_input_tokens,
COALESCE(SUM(g.output_tokens), 0) AS output_tokens,
AVG(g.output_tokens) AS avg_output_tokens,
MIN(g.output_tokens) AS min_output_tokens,
MAX(g.output_tokens) AS max_output_tokens,
COALESCE(SUM(g.total_tokens), 0) AS total_tokens,
AVG(g.total_tokens) AS avg_total_tokens,
MIN(g.total_tokens) AS min_total_tokens,
MAX(g.total_tokens) AS max_total_tokens,
COALESCE(SUM(g.latency::double precision / 1000000000.0), 0) AS latency_seconds,
AVG(g.latency::double precision / 1000000000.0) AS avg_latency_seconds,
MIN(g.latency::double precision / 1000000000.0) AS min_latency_seconds,
MAX(g.latency::double precision / 1000000000.0) AS max_latency_seconds,
COALESCE(SUM(g.api_cost), 0) AS api_cost,
AVG(g.api_cost) AS avg_api_cost,
MIN(g.api_cost) AS min_api_cost,
MAX(g.api_cost) AS max_api_cost,
COALESCE(SUM(g.energy_cost), 0) AS energy_cost,
AVG(g.energy_cost) AS avg_energy_cost,
MIN(g.energy_cost) AS min_energy_cost,
MAX(g.energy_cost) AS max_energy_cost,
COALESCE(SUM(LENGTH(g.output_text)), 0) AS output_length,
AVG(LENGTH(g.output_text)) AS avg_output_length,
MIN(LENGTH(g.output_text)) AS min_output_length,
MAX(LENGTH(g.output_text)) AS max_output_length
`

func generationMetricsQueries(rangeEnd time.Time) []metricsBenchmarkQuery {
	queries := []metricsBenchmarkQuery{
		{name: "baseline_count_all_generations", sql: "SELECT COUNT(*) FROM generations"},
	}
	defaultArgs := []any{rangeEnd.AddDate(0, 0, -generationMetricDefaultLookbackDays), rangeEnd}

	for _, slice := range generationMetricSlices {
		queries = append(queries, metricsBenchmarkQuery{
			name:     fmt.Sprintf("last_%d_days_totals_by_%s", generationMetricDefaultLookbackDays, slice.name),
			dayLimit: generationMetricDefaultLookbackDays,
			sql:      buildGenerationMetricQuery(generationMetricsTotals, slice, "", true),
			args:     defaultArgs,
		})
	}

	for _, window := range generationMetricWindows {
		for _, slice := range generationMetricSlices {
			queries = append(queries, metricsBenchmarkQuery{
				name:     fmt.Sprintf("last_%d_days_%s_totals_by_%s", generationMetricDefaultLookbackDays, window.name, slice.name),
				dayLimit: generationMetricDefaultLookbackDays,
				sql:      buildGenerationMetricQuery(generationMetricsTotals, slice, window.unit, true),
				args:     defaultArgs,
			})
		}
	}

	for _, metric := range generationShareMetrics {
		for _, slice := range generationMetricSlices {
			share := fmt.Sprintf("(%s)::numeric / NULLIF(SUM(%s) OVER (), 0) AS share", metric.expression, metric.expression)
			queries = append(queries, metricsBenchmarkQuery{
				name:     fmt.Sprintf("last_%d_days_share_%s_by_%s", generationMetricDefaultLookbackDays, metric.name, slice.name),
				dayLimit: generationMetricDefaultLookbackDays,
				sql:      buildGenerationMetricQuery(metric.expression+" AS "+metric.name+",\n"+share, slice, "", true),
				args:     defaultArgs,
			})
		}
	}

	// Keep alternate date ranges to two examples so the suite stays reasonably small.
	for _, days := range generationMetricLookbackDays {
		if days == generationMetricDefaultLookbackDays {
			continue
		}
		args := []any{rangeEnd.AddDate(0, 0, -days), rangeEnd}
		for _, example := range generationMetricLookbackExamples {
			queries = append(queries, metricsBenchmarkQuery{
				name:     fmt.Sprintf("last_%d_days_%s", days, example.name),
				dayLimit: days,
				sql:      buildGenerationMetricQuery(generationMetricsTotals, example.slice, example.window, true),
				args:     args,
			})
		}
	}

	return queries
}

func buildGenerationMetricQuery(metrics string, slice metricSlice, window string, filterByTime bool) string {
	selectDimensions := make([]string, 0, 2)
	groupDimensions := make([]string, 0, 2)
	if window != "" {
		truncatedTime := "DATE_TRUNC('" + window + "', g.started)"
		selectDimensions = append(selectDimensions, truncatedTime+" AS time_window")
		groupDimensions = append(groupDimensions, truncatedTime)
	}
	if slice.expression != "" {
		selectDimensions = append(selectDimensions, slice.expression+" AS slice")
		groupDimensions = append(groupDimensions, slice.expression)
	}

	query := "SELECT "
	if len(selectDimensions) > 0 {
		query += strings.Join(selectDimensions, ", ") + ",\n       "
	}
	query += metrics + generationMetricsFrom
	if filterByTime {
		query += "WHERE g.started >= $1 AND g.started < $2\n"
	}
	if len(groupDimensions) > 0 {
		query += "GROUP BY " + strings.Join(groupDimensions, ", ") + "\n"
	}
	return query
}

// BenchmarkGenerationMetricsSQL runs named SQL queries against seeded
// PostgreSQL data.
func BenchmarkGenerationMetricsSQL(b *testing.B) {
	configs := []struct {
		name string
		cfg  generationMetricsConfig
	}{
		{"100k", oneHundredThousandGenerations()},
		{"100k_with_index", oneHundredThousandGenerationsWithIndex()},
		{"100k_random_seed", oneHundredThousandGenerationsRandomSeed()},
		{"1m", oneMillionGenerations()},
		// TODO: Add more dataset-size configurations here to compare scaling.
	}
	for _, dataset := range configs {
		queries := generationMetricsQueries(dataset.cfg.StartedTo)
		b.Run(dataset.name, func(b *testing.B) {
			b.StopTimer() // Database creation and seeding are reported separately, not benchmarked.
			ctx := context.Background()
			setupStarted := time.Now()
			db, cleanup := openMetricsTestDB(b, ctx)
			defer cleanup()

			if err := generateMetricsData(ctx, db, dataset.cfg); err != nil {
				b.Fatalf("generate benchmark data: %v", err)
			}
			b.Logf("fixture seed: %d; generations: %d-%d", dataset.cfg.Seed, dataset.cfg.Generations.Min, dataset.cfg.Generations.Max)

			if dataset.cfg.IndexStarted {
				indexStarted := time.Now()
				if _, err := db.ExecContext(ctx, "CREATE INDEX generations_started_idx ON generations (started)"); err != nil {
					b.Fatalf("create started index: %v", err)
				}
				b.Logf("created started index in %s", time.Since(indexStarted))
			}
			analyzeStarted := time.Now()
			if _, err := db.ExecContext(ctx, "ANALYZE generations"); err != nil {
				b.Fatalf("analyze generations: %v", err)
			}
			b.Logf("analyzed generations in %s", time.Since(analyzeStarted))

			generationCounts, err := countGenerationsByWindow(ctx, db, dataset.cfg.StartedTo)
			if err != nil {
				b.Fatalf("count benchmark generations: %v", err)
			}
			b.Logf("matched generations (all): %d", generationCounts[0])
			for _, days := range generationMetricLookbackDays {
				b.Logf("matched generations (last %d days): %d", days, generationCounts[days])
			}
			for i := range queries {
				queries[i].matchedGenerations = generationCounts[queries[i].dayLimit]
			}
			b.Logf("database setup (create, migrate, seed, index, analyze) took %s", time.Since(setupStarted))

			for _, query := range queries {
				b.Run(query.name, func(b *testing.B) {
					b.ReportAllocs()
					b.ResetTimer()
					var resultRows int64
					for range b.N {
						rows, err := runMetricsQuery(ctx, db, query.sql, query.args)
						if err != nil {
							b.Fatalf("query %q: %v", query.name, err)
						}
						resultRows += rows
					}
					b.StopTimer()
					b.ReportMetric(b.Elapsed().Seconds()/float64(b.N), "sec/op")
					b.ReportMetric(float64(query.matchedGenerations), "generations")
					b.ReportMetric(float64(resultRows)/float64(b.N), "rows/op")
				})
			}
		})
	}
}

// TestGenerateMetricsData checks generated counts, parent assignments, and metric ranges.
func TestGenerateMetricsData(t *testing.T) {
	ctx := context.Background()
	db, cleanup := openMetricsTestDB(t, ctx)
	defer cleanup()

	cfg := generationMetricsConfig{
		Seed:   42,
		Agents: intRange{2, 2}, TasksPerAgent: intRange{2, 2},
		ReleasesPerTask: intRange{1, 1}, ExperimentsPerTask: intRange{1, 1},
		Environments: intRange{3, 3},
		Providers:    intRange{2, 2}, ModelsPerProvider: intRange{2, 2},
		Generations: intRange{100, 100}, ReleaseFactor: 0.9, ErrorFactor: 0.25,
		StartedFrom: time.Date(2020, time.January, 1, 0, 0, 0, 0, time.UTC),
		StartedTo:   time.Date(2020, time.April, 1, 0, 0, 0, 0, time.UTC),
		InputTokens: intRange{10, 20}, OutputTokens: intRange{5, 15},
		OutputLength: intRange{5, 20}, LatencyMin: 50 * time.Millisecond, LatencyMax: time.Second,
		APICost: floatRange{0, 0.1}, EnergyCost: floatRange{0, 0.05},
		Invocations: intRange{1, 4}, ToolCalls: intRange{0, 2},
		InputModalities:  map[modality.Modality]float64{modality.Text: 0.6, modality.Image: 0.4},
		OutputModalities: map[modality.Modality]float64{modality.Text: 0.7, modality.Audio: 0.3},
	}
	require.NoError(t, generateMetricsData(ctx, db, cfg))

	assertTableCount := func(table string, want int) {
		t.Helper()
		var count int
		require.NoError(t, db.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+table).Scan(&count))
		require.Equal(t, want, count, table+" row count")
	}
	assertTableCount("agents", 2)
	assertTableCount("tasks", 4)
	assertTableCount("providers", 2)
	assertTableCount("environments", 3)
	assertTableCount("models", 4)
	assertTableCount("releases", 4)
	assertTableCount("experiments", 4)
	assertTableCount("generations", 100)

	var inputText, inputImage, outputText, outputAudio int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT
		COUNT(*) FILTER (WHERE input_modality = $1),
		COUNT(*) FILTER (WHERE input_modality = $2),
		COUNT(*) FILTER (WHERE output_modality = $3),
		COUNT(*) FILTER (WHERE output_modality = $4)
		FROM generations`, int16(modality.Text), int16(modality.Image), int16(modality.Text), int16(modality.Audio)).
		Scan(&inputText, &inputImage, &outputText, &outputAudio))
	require.Equal(t, 60, inputText)
	require.Equal(t, 40, inputImage)
	require.Equal(t, 70, outputText)
	require.Equal(t, 30, outputAudio)

	var releaseGenerations, experimentGenerations int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT
		COUNT(*) FILTER (WHERE release_id IS NOT NULL),
		COUNT(*) FILTER (WHERE experiment_id IS NOT NULL)
		FROM generations`).Scan(&releaseGenerations, &experimentGenerations))
	require.Equal(t, 90, releaseGenerations)
	require.Equal(t, 10, experimentGenerations)

	var invalidParents, invalidMetrics int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT COUNT(*) FROM generations
		WHERE (release_id IS NULL) = (experiment_id IS NULL)`).Scan(&invalidParents))
	require.Zero(t, invalidParents, "each generation must have exactly one parent")

	var invalidModelLinks int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT COUNT(*)
		FROM generations g
		LEFT JOIN releases r ON r.id = g.release_id
		LEFT JOIN experiments e ON e.id = g.experiment_id
		LEFT JOIN models m ON (
			(g.release_id IS NOT NULL AND m.provider_id = r.provider_id AND m.slug = g.model->>'slug') OR
			(g.experiment_id IS NOT NULL AND m.id = e.model_id AND m.slug = g.model->>'slug')
		)
		WHERE m.id IS NULL`).Scan(&invalidModelLinks))
	require.Zero(t, invalidModelLinks, "generation model must match its release provider or experiment model")

	require.NoError(t, db.QueryRowContext(ctx, `SELECT COUNT(*) FROM generations
		WHERE started < $1 OR started >= $2
		OR latency < $3 OR latency > $4
		OR input_tokens NOT BETWEEN $5 AND $6
		OR output_tokens NOT BETWEEN $7 AND $8
		OR LENGTH(output_text) NOT BETWEEN $9 AND $10
		OR invocations NOT BETWEEN $11 AND $12
		OR tool_calls NOT BETWEEN $13 AND $14`,
		cfg.StartedFrom, cfg.StartedTo, int64(cfg.LatencyMin), int64(cfg.LatencyMax),
		cfg.InputTokens.Min, cfg.InputTokens.Max, cfg.OutputTokens.Min, cfg.OutputTokens.Max,
		cfg.OutputLength.Min, cfg.OutputLength.Max, cfg.Invocations.Min, cfg.Invocations.Max,
		cfg.ToolCalls.Min, cfg.ToolCalls.Max).Scan(&invalidMetrics))
	require.Zero(t, invalidMetrics, "generation metrics must be within configured ranges")

	var errors int
	require.NoError(t, db.QueryRowContext(ctx, "SELECT COUNT(*) FROM generations WHERE error IS NOT NULL").Scan(&errors))
	require.Greater(t, errors, 0, "error factor should generate some failed rows")
	require.Less(t, errors, 100, "error factor should leave some successful rows")

	for _, query := range generationMetricsQueries(cfg.StartedTo) {
		t.Run(query.name, func(t *testing.T) {
			_, err := runMetricsQuery(ctx, db, query.sql, query.args)
			require.NoError(t, err, "query: %s", query.name)
		})
	}
}

// intRange is an inclusive integer range for fixture counts and metrics.
type intRange struct {
	Min int
	Max int
}

// floatRange is an inclusive range for generated metric values.
type floatRange struct {
	Min float64
	Max float64
}

// modelRef links a model row to the slug stored on its generation.
type modelRef struct {
	id   ulid.ULID
	slug string
}

type generationParent struct {
	id    ulid.ULID
	model modelRef
}

// generationMetricsConfig controls the repeatable fixture dataset.
type generationMetricsConfig struct {
	Seed         int64
	IndexStarted bool

	Agents, TasksPerAgent               intRange
	ReleasesPerTask, ExperimentsPerTask intRange
	Environments                        intRange
	Providers, ModelsPerProvider        intRange
	Generations                         intRange
	ReleaseFactor, ErrorFactor          float64

	StartedFrom, StartedTo                  time.Time
	InputTokens, OutputTokens, OutputLength intRange
	LatencyMin, LatencyMax                  time.Duration
	APICost, EnergyCost                     floatRange
	Invocations, ToolCalls                  intRange
	// Modality shares are fractions from 0 to 1 and must sum to 1 for each map.
	InputModalities, OutputModalities map[modality.Modality]float64
}

// oneHundredThousandGenerations produces 100,000 generations over 90 days with
// varied input/output modality shares across several agents, tasks, releases,
// experiments, providers, and models. Uses a stable seed value.
func oneHundredThousandGenerations() generationMetricsConfig {
	return generationMetricsConfig{
		Seed:   20200331,
		Agents: intRange{4, 8}, TasksPerAgent: intRange{3, 8},
		ReleasesPerTask: intRange{2, 5}, ExperimentsPerTask: intRange{3, 8},
		Environments: intRange{2, 6},
		Providers:    intRange{4, 10}, ModelsPerProvider: intRange{3, 8},
		Generations: intRange{100_000, 100_000}, ReleaseFactor: 0.95, ErrorFactor: 0.05,
		StartedFrom: time.Date(2020, time.January, 1, 0, 0, 0, 0, time.UTC),
		StartedTo:   time.Date(2020, time.April, 1, 0, 0, 0, 0, time.UTC),
		InputTokens: intRange{100, 5_000}, OutputTokens: intRange{100, 10_000},
		OutputLength: intRange{100, 1_000}, LatencyMin: 250 * time.Millisecond, LatencyMax: 30 * time.Second,
		APICost: floatRange{0, 1}, EnergyCost: floatRange{0, 0.1},
		Invocations: intRange{1, 8}, ToolCalls: intRange{0, 5},
		InputModalities: map[modality.Modality]float64{
			modality.Text: 0.5, modality.Image: 0.1, modality.Audio: 0.1, modality.Text | modality.Image: 0.3,
		},
		OutputModalities: map[modality.Modality]float64{
			modality.Text: 0.6, modality.Image: 0.2, modality.Audio: 0.1, modality.Text | modality.Image: 0.1,
		},
	}
}

// oneHundredThousandGenerationsRandomSeed returns a config with a random seed for 100,000 generations.
func oneHundredThousandGenerationsRandomSeed() generationMetricsConfig {
	config := oneHundredThousandGenerations()
	config.Seed = time.Now().UnixNano()
	return config
}

// oneHundredThousandGenerationsWithIndex returns the fixed 100,000-row config with a started index.
func oneHundredThousandGenerationsWithIndex() generationMetricsConfig {
	config := oneHundredThousandGenerations()
	config.IndexStarted = true
	return config
}

// oneMillionGenerations returns a deterministic 1,000,000-generation config.
func oneMillionGenerations() generationMetricsConfig {
	config := oneHundredThousandGenerations()
	config.Generations.Min = 1_000_000
	config.Generations.Max = 1_000_000
	return config
}

// generateMetricsData inserts linked parents and seeded generations in one transaction.
func generateMetricsData(ctx context.Context, db *tidal.DB, cfg generationMetricsConfig) error {
	if !cfg.StartedTo.After(cfg.StartedFrom) || cfg.ReleaseFactor < 0 || cfg.ReleaseFactor > 1 || cfg.ErrorFactor < 0 || cfg.ErrorFactor > 1 {
		return fmt.Errorf("invalid generation metrics fixture config")
	}
	for _, r := range []intRange{cfg.Agents, cfg.TasksPerAgent, cfg.Providers, cfg.Environments, cfg.ModelsPerProvider, cfg.ReleasesPerTask, cfg.ExperimentsPerTask, cfg.Generations} {
		if r.Min < 1 || r.Max < r.Min {
			return fmt.Errorf("record count ranges must be positive with max >= min")
		}
	}
	for _, r := range []intRange{cfg.InputTokens, cfg.OutputTokens, cfg.OutputLength, cfg.Invocations, cfg.ToolCalls} {
		if r.Min < 0 || r.Max < r.Min {
			return fmt.Errorf("metric ranges must be non-negative with max >= min")
		}
	}
	if cfg.LatencyMin <= 0 || cfg.LatencyMax < cfg.LatencyMin || cfg.APICost.Min < 0 || cfg.APICost.Max < cfg.APICost.Min || cfg.EnergyCost.Min < 0 || cfg.EnergyCost.Max < cfg.EnergyCost.Min {
		return fmt.Errorf("invalid latency or cost range")
	}

	rng := rand.New(rand.NewSource(cfg.Seed))
	newID := func() ulid.ULID { return ulid.MustNew(ulid.Timestamp(cfg.StartedFrom), rng) }
	tx, err := db.SQLDB().BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Create agents and tasks first; releases and experiments belong to tasks.
	var tasks []ulid.ULID
	for i := 0; i < randomIn(rng, cfg.Agents); i++ {
		agentID := newID()
		if _, err = tx.ExecContext(ctx, "INSERT INTO agents (id, name, slug) VALUES ($1, $2, $3)", agentID, fmt.Sprintf("Agent %d", i+1), fmt.Sprintf("agent-%d", i+1)); err != nil {
			return fmt.Errorf("insert agent: %w", err)
		}
		for j := 0; j < randomIn(rng, cfg.TasksPerAgent); j++ {
			taskID := newID()
			tasks = append(tasks, taskID)
			if _, err = tx.ExecContext(ctx, "INSERT INTO tasks (id, agent_id, name, slug) VALUES ($1, $2, $3, $4)", taskID, agentID, fmt.Sprintf("Task %d", len(tasks)), fmt.Sprintf("task-%d", len(tasks))); err != nil {
				return fmt.Errorf("insert task: %w", err)
			}
		}
	}

	var providers, environments []ulid.ULID
	modelsByProvider := make(map[ulid.ULID][]modelRef)
	var models []modelRef
	for i := 0; i < randomIn(rng, cfg.Providers); i++ {
		id := newID()
		providers = append(providers, id)
		if _, err = tx.ExecContext(ctx, `INSERT INTO providers (id, name, slug, endpoint, catalog_url)
			VALUES ($1, $2, $3, $4, $5)`, id, fmt.Sprintf("Provider %d", i+1), fmt.Sprintf("provider-%d", i+1), "https://example.invalid/api", "https://example.invalid/models"); err != nil {
			return fmt.Errorf("insert provider: %w", err)
		}

		for j := 0; j < randomIn(rng, cfg.ModelsPerProvider); j++ {
			modelID := newID()
			modelSlug := fmt.Sprintf("model-%d", len(models)+1)
			model := modelRef{id: modelID, slug: modelSlug}
			models = append(models, model)
			modelsByProvider[id] = append(modelsByProvider[id], model)
			if _, err = tx.ExecContext(ctx, `INSERT INTO models (id, provider_id, name, slug)
				VALUES ($1, $2, $3, $4)`, modelID, id, fmt.Sprintf("Model %d", len(models)), modelSlug); err != nil {
				return fmt.Errorf("insert model: %w", err)
			}
		}
	}

	for i := 0; i < randomIn(rng, cfg.Environments); i++ {
		environmentID := newID()
		providerID := providers[rng.Intn(len(providers))]
		environments = append(environments, environmentID)
		if _, err = tx.ExecContext(ctx, `INSERT INTO environments (id, name, slug, provider_id)
			VALUES ($1, $2, $3, $4)`, environmentID, fmt.Sprintf("Environment %d", i+1), fmt.Sprintf("environment-%d", i+1), providerID); err != nil {
			return fmt.Errorf("insert environment: %w", err)
		}
	}

	var releases, experiments []generationParent
	for _, taskID := range tasks {
		for i := 0; i < randomIn(rng, cfg.ReleasesPerTask); i++ {
			environmentID := environments[rng.Intn(len(environments))]
			providerID := providers[rng.Intn(len(providers))]
			model := modelsByProvider[providerID][rng.Intn(len(modelsByProvider[providerID]))]
			releaseID := newID()
			releases = append(releases, generationParent{id: releaseID, model: model})
			if _, err = tx.ExecContext(ctx, `INSERT INTO releases (id, task_id, environment_id, provider_id, version, horizon)
				VALUES ($1, $2, $3, $4, $5, '{}'::jsonb)`, releaseID, taskID, environmentID, providerID, fmt.Sprintf("1.0.%d", i+1)); err != nil {
				return fmt.Errorf("insert release: %w", err)
			}
		}
		for i := 0; i < randomIn(rng, cfg.ExperimentsPerTask); i++ {
			model := models[rng.Intn(len(models))]
			experimentID := newID()
			experiments = append(experiments, generationParent{id: experimentID, model: model})
			if _, err = tx.ExecContext(ctx, `INSERT INTO experiments (id, name, slug, task_id, model_id)
				VALUES ($1, $2, $3, $4, $5)`, experimentID, fmt.Sprintf("Experiment %d", len(experiments)), fmt.Sprintf("experiment-%d", len(experiments)), taskID, model.id); err != nil {
				return fmt.Errorf("insert experiment: %w", err)
			}
		}
	}

	generationCount := randomIn(rng, cfg.Generations)
	inputModalities, err := modalityAssignments(rng, generationCount, cfg.InputModalities)
	if err != nil {
		return err
	}
	outputModalities, err := modalityAssignments(rng, generationCount, cfg.OutputModalities)
	if err != nil {
		return err
	}
	releaseCount := int(float64(generationCount)*cfg.ReleaseFactor + 0.5)
	batchSize := generationInsertBatchSize
	for start := 0; start < generationCount; start += batchSize {
		end := min(start+batchSize, generationCount)
		args := make([]any, 0, (end-start)*18)
		var values strings.Builder
		for i := start; i < end; i++ {
			if i > start {
				values.WriteString(", ")
			}
			first := len(args) + 1
			values.WriteByte('(')
			for column := range 18 {
				if column > 0 {
					values.WriteString(", ")
				}
				values.WriteByte('$')
				values.WriteString(strconv.Itoa(first + column))
			}
			values.WriteByte(')')

			var releaseID, experimentID any
			var parent generationParent
			if i < releaseCount {
				parent = releases[rng.Intn(len(releases))]
				releaseID = parent.id
			} else {
				parent = experiments[rng.Intn(len(experiments))]
				experimentID = parent.id
			}
			inputTokens, outputTokens := randomIn(rng, cfg.InputTokens), randomIn(rng, cfg.OutputTokens)
			model := parent.model
			started := cfg.StartedFrom.Add(time.Duration(rng.Int63n(int64(cfg.StartedTo.Sub(cfg.StartedFrom)))))
			var failure any
			if rng.Float64() < cfg.ErrorFactor {
				failure = "simulated error"
			}
			args = append(args, newID(), releaseID, experimentID, fmt.Sprintf("Generation %d", i+1), failure,
				fmt.Sprintf(`{"slug":%q}`, model.slug), int16(inputModalities[i]), int16(outputModalities[i]),
				strings.Repeat("x", randomIn(rng, cfg.OutputLength)), started,
				int64(cfg.LatencyMin)+rng.Int63n(int64(cfg.LatencyMax-cfg.LatencyMin)+1), inputTokens, outputTokens, inputTokens+outputTokens,
				random4DecimalFloatIn(rng, cfg.APICost), random4DecimalFloatIn(rng, cfg.EnergyCost),
				randomIn(rng, cfg.Invocations), randomIn(rng, cfg.ToolCalls))
		}
		query := `INSERT INTO generations (id, release_id, experiment_id, title, error, model, input_modality, output_modality, output_text, started,
			latency, input_tokens, output_tokens, total_tokens, api_cost, energy_cost, invocations, tool_calls) VALUES ` + values.String()
		if _, err = tx.ExecContext(ctx, query, args...); err != nil {
			return fmt.Errorf("insert generation batch %d: %w", start, err)
		}
	}
	return tx.Commit()
}

// openMetricsTestDB creates a fresh migrated database using Tidal's Postgres test provider.
func openMetricsTestDB(b testing.TB, ctx context.Context) (*tidal.DB, func()) {
	b.Helper()
	conftest.LoadEnv(b)
	provider := &tsuit.PostgresProvider{}
	adminDSN, err := provider.ResolveDSN("")
	if err != nil {
		b.Skipf("configure PostgreSQL to run this benchmark: %v", err)
	}
	if adminDSN.Path != "postgres" {
		b.Fatalf("benchmark requires PostgreSQL maintenance connection settings for database postgres; Tidal creates and drops the disposable benchmark database")
	}
	databaseDSN, err := provider.CreateDB(ctx, adminDSN)
	if err != nil {
		b.Fatalf("create benchmark database: %v", err)
	}
	db, err := tidal.Open(ctx, databaseDSN)
	if err != nil {
		_ = provider.DropDB(ctx, databaseDSN)
		b.Fatalf("open benchmark database: %v", err)
	}
	migrations, err := postgres.LoadMigrations()
	if err == nil {
		err = migrations.Apply(ctx, db, pkg.Version(true))
	}
	if err != nil {
		_ = db.Close()
		_ = provider.DropDB(ctx, databaseDSN)
		b.Fatalf("migrate benchmark database: %v", err)
	}
	return db, func() {
		if err := db.Close(); err != nil {
			b.Errorf("close benchmark database: %v", err)
		}
		if err := provider.DropDB(ctx, databaseDSN); err != nil {
			b.Errorf("drop benchmark database: %v", err)
		}
	}
}

func countGenerationsByWindow(ctx context.Context, db *tidal.DB, rangeEnd time.Time) (map[int]int64, error) {
	counts := make(map[int]int64, len(generationMetricLookbackDays)+1)
	var count int64
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM generations").Scan(&count); err != nil {
		return nil, err
	}
	counts[0] = count

	for _, days := range generationMetricLookbackDays {
		start := rangeEnd.AddDate(0, 0, -days)
		if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM generations
			WHERE started >= $1 AND started < $2`, start, rangeEnd).Scan(&count); err != nil {
			return nil, err
		}
		counts[days] = count
	}
	return counts, nil
}

// runMetricsQuery executes a benchmark query, consumes all result rows, and returns their count.
func runMetricsQuery(ctx context.Context, db *tidal.DB, query string, args []any) (int64, error) {
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		return 0, err
	}
	values, destinations := make([]any, len(columns)), make([]any, len(columns))
	for i := range values {
		destinations[i] = &values[i]
	}
	var resultRows int64
	for rows.Next() {
		if err := rows.Scan(destinations...); err != nil {
			return resultRows, err
		}
		resultRows++
	}
	return resultRows, rows.Err()
}

// randomIn returns a seeded value from an inclusive range.
func randomIn(rng *rand.Rand, values intRange) int {
	return values.Min + rng.Intn(values.Max-values.Min+1)
}

// random4DecimalFloatIn returns a seeded metric value rounded to four decimal places.
func random4DecimalFloatIn(rng *rand.Rand, values floatRange) float64 {
	return float64(rng.Int63n(int64((values.Max-values.Min)*10_000)+1))/10_000 + values.Min
}

// modalityAssignments creates a shuffled list with exact counts from the requested shares.
func modalityAssignments(rng *rand.Rand, count int, shares map[modality.Modality]float64) ([]modality.Modality, error) {
	if len(shares) == 0 {
		return nil, fmt.Errorf("modality shares must not be empty")
	}
	var total float64
	keys := make([]modality.Modality, 0, len(shares))
	for value, share := range shares {
		if math.IsNaN(share) || math.IsInf(share, 0) || share < 0 || share > 1 {
			return nil, fmt.Errorf("modality share for %s must be between 0 and 1", value)
		}
		total += share
		keys = append(keys, value)
	}
	if math.Abs(total-1) > 1e-9 {
		return nil, fmt.Errorf("modality shares must sum to 1, got %g", total)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })

	counts := make([]int, len(keys))
	remainders := make([]float64, len(keys))
	assigned := 0
	for i, key := range keys {
		exact := float64(count) * shares[key]
		counts[i] = int(math.Floor(exact))
		remainders[i] = exact - float64(counts[i])
		assigned += counts[i]
	}
	order := make([]int, len(keys))
	for i := range order {
		order[i] = i
	}
	sort.Slice(order, func(i, j int) bool {
		if remainders[order[i]] == remainders[order[j]] {
			return keys[order[i]] < keys[order[j]]
		}
		return remainders[order[i]] > remainders[order[j]]
	})
	for i := 0; assigned < count; i++ {
		counts[order[i%len(order)]]++
		assigned++
	}

	assignments := make([]modality.Modality, 0, count)
	for i, key := range keys {
		for range counts[i] {
			assignments = append(assignments, key)
		}
	}
	rng.Shuffle(len(assignments), func(i, j int) {
		assignments[i], assignments[j] = assignments[j], assignments[i]
	})
	return assignments, nil
}

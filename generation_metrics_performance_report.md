# Generation Metrics SQL Performance Report

## Executive Summary

**Is ad-hoc SQL fast enough?**

- **At 100k generations:** The fresh one-shot run measured the 30-day totals-by-all query at **51.7 ms** and shares-by-all at **18.6 ms** (100k fixed dataset).
- **At 1m generations:** The 30-day totals-by-all query took **606 ms**; family medians ranged from **1.61–2.02 s** for grouped totals and **196 ms** for shares.
- **High-cardinality slices are a separate risk:** Grouping hourly by release over 90 days at 1m rows returns **233,270 rows** (~176 MB, 12.26M allocations) in **6.74 s**.

**Should we add an index on `generations.started`?**

- **No clear overall win.** In the fresh single-run comparison at 100k, the handwritten combined query was **5.9% faster** with the index (325.7 → 306.4 ms). Query-family changes were mixed; see the one-shot index comparison below. The older 100x A/B remains included for repeatability context.
- No execution plans were captured; run `EXPLAIN (ANALYZE, BUFFERS)` before deciding whether to add the index.

---

## Query-Family Benchmarks

Each value below is the median `sec/op` across slices in that query family from a fresh single-run benchmark (`-benchtime=1x`). The baseline is `SELECT COUNT(*) FROM generations` across the entire dataset; the final columns show query time increase relative to that baseline. One-shot timings are noisy and are indicative, not multi-run averages.

### Baseline Count and Default 30-Day Lookback

| Query               | 100k fixed | Increase vs baseline |       1m | Increase vs baseline |
| ------------------- | ---------: | -------------------: | -------: | -------------------: |
| Baseline: count all |  0.00625 s |                    — | 0.0922 s |                    — |
| Totals by slice     |   0.0569 s |                +810% |  1.005 s |                +991% |
| Hourly totals       |    0.144 s |              +2,208% |  2.019 s |              +2,090% |
| Daily totals        |    0.118 s |              +1,790% |  1.983 s |              +2,052% |
| Weekly totals       |    0.112 s |              +1,687% |  1.780 s |              +1,831% |
| Monthly totals      |    0.123 s |              +1,859% |  1.612 s |              +1,649% |
| Shares              |   0.0177 s |                +183% |  0.196 s |                +112% |

### Lookback Window Comparison (90 / 30 / 15 / 7 Days)

Tested on two representative queries: unwindowed totals across all generations, and high-cardinality hourly totals by release.

| Lookback           | 100k matched | Totals by all | Increase vs count-all | Hourly by release | Increase vs count-all | 1m matched | Totals by all | Increase vs count-all | Hourly by release | Increase vs count-all |
| ------------------ | -----------: | ------------: | --------------------: | ----------------: | --------------------: | ---------: | ------------: | --------------------: | ----------------: | --------------------: |
| Count-all baseline |      100,000 |     0.00625 s |                     — |         0.00625 s |                     — |  1,000,000 |      0.0922 s |                     — |          0.0922 s |                     — |
| 90 days            |       98,899 |       0.141 s |               +2,164% |           0.757 s |              +12,013% |    989,028 |       1.757 s |               +1,806% |           6.744 s |               +7,218% |
| 30 days            |       32,978 |      0.0517 s |                 +727% |           0.219 s |               +3,395% |    329,657 |       0.606 s |                 +558% |           2.258 s |               +2,350% |
| 15 days            |       16,496 |      0.0497 s |                 +694% |           0.115 s |               +1,741% |    164,540 |       0.681 s |                 +639% |           1.023 s |               +1,010% |
| 7 days             |        7,727 |      0.0369 s |                 +489% |          0.0633 s |                 +913% |     77,208 |       0.425 s |                 +362% |           0.586 s |                 +536% |

### Key Takeaways on Cardinality & Result Size

- **Count-all baseline:** `SELECT COUNT(*) FROM generations` took **6.25 ms** at 100k and **92.2 ms** at 1m. The query-family table and lookback table show each query's increase over this baseline.
- **Hourly grouping expands output and memory:** On fixed 100k (30 days), hourly-by-all returned 720 rows (0.121 s) and hourly-by-release returned 26,550 rows (0.219 s, ~20 MB/op, 1.37M allocs/op). Over 90 days, hourly-by-release returned 79,409 rows (0.757 s) at 100k and **233,270 rows** (6.744 s, ~176 MB/op, 12.26M allocs/op) at 1m.

---

## Combined Daily-Window Query

This handwritten query returns **one row per calendar day** (91 rows across Jan 1–Apr 1) with:

- Generation and error counts, plus `SUM`/`AVG`/`MIN`/`MAX` for invocations, tool calls, tokens, latency (seconds), API/energy cost, and output length.
- Trailing 1-day and 7-day input/output token totals and error rates, with day-over-day percent changes.
- 7-day generation and API-cost trends.
- Zero-filled empty dates so row-based windows stay aligned to calendar days (`AVG`/`MIN`/`MAX` remain `NULL` on empty days).

### Scaling: 100k vs. 1m (Fresh Single-Run `-benchtime=1x`)

| Dataset                              | Matched generations | Combined query | Rows/op | Increase vs count-all baseline |
| ------------------------------------ | ------------------: | -------------: | ------: | -----------------------------: |
| 100k fixed seed                      |             100,000 |       0.3257 s |      91 |                        +5,109% |
| 100k fixed seed with `started` index |             100,000 |       0.3064 s |      91 |                        +4,821% |
| 100k random seed                     |             100,000 |       0.3132 s |      91 |                        +5,049% |
| 1m fixed seed                        |           1,000,000 |        6.249 s |      91 |                        +6,682% |

The 1m combined query took **19.2x** the 100k fixed-seed time (6.249 s vs. 0.326 s). The index changed the single-run 100k combined-query time by **5.9% faster**.

### Fresh 100k SQL Index A/B (Single Run)

One-shot values from the same fresh benchmark run; percent change is indexed versus no-index. Positive means faster, negative means slower. Single-run differences are noisy.

| Query                      |  No index | With index |       Change |
| -------------------------- | --------: | ---------: | -----------: |
| Count all baseline         | 0.00625 s |  0.00622 s |  0.5% faster |
| Totals by all, 90 days     |  0.1415 s |   0.1364 s |  3.6% faster |
| Totals by all, 30 days     |  0.0517 s |   0.0535 s |  3.4% slower |
| Totals by all, 15 days     |  0.0497 s |   0.0393 s | 20.9% faster |
| Totals by all, 7 days      |  0.0369 s |   0.0366 s |  0.7% faster |
| Hourly by release, 90 days |  0.7572 s |   0.7732 s |  2.1% slower |
| Hourly by release, 30 days |  0.2185 s |   0.2136 s |  2.3% faster |
| Hourly by release, 15 days |  0.1151 s |   0.1222 s |  6.2% slower |
| Hourly by release, 7 days  |  0.0633 s |   0.0664 s |  4.8% slower |

### Historical 100k `started` Index A/B (`10x` and `100x`)

These earlier repeated-run results are retained for context; they are separate from the fresh one-shot run above. Both configurations used the same fixed seed and returned 91 rows/op. No-index ran first, followed by indexed.

| Runs | No index | With index | Indexed improvement | B/op (no index / index) | Allocations/op (no index / index) |
| ---: | -------: | ---------: | ------------------: | ----------------------: | --------------------------------: |
|  10x | 0.3260 s |   0.2883 s |    0.0377 s (11.6%) |       129,939 / 129,912 |                     8,299 / 8,299 |
| 100x | 0.3268 s |   0.2802 s |    0.0466 s (14.3%) |       127,063 / 127,063 |                     8,291 / 8,291 |

The `100x` run closely matches `10x`, showing a consistent **~14% speedup** with identical allocations.

### Sample Output: Seven Mid-Range Days (Feb 10–16, 2020)

Taken from the fixed-seed 100k dataset. Windows are computed over the full Jan 1–Apr 1 range before slicing to these seven days, so each 7-day figure includes the six prior days. Token totals are in **Mtok** (million tokens) shown as `1d / 7d`. All changes are relative percent changes versus the previous day's window (including error rate, which is a relative percent change rather than percentage points).

| Date   | Generations / errors | Input tokens (Mtok, 1d / 7d) | Input change (% 1d / 7d) | Output tokens (Mtok, 1d / 7d) | Output change (% 1d / 7d) |   Error rate (1d / 7d; % change) | 7d generations | API cost (USD; 7d % change) |
| ------ | -------------------: | ---------------------------: | -----------------------: | ----------------------------: | ------------------------: | -------------------------------: | -------------: | --------------------------: |
| Feb 10 |           1,102 / 63 |                 2.86 / 19.40 |          +2.26% / +0.56% |                  5.80 / 38.91 |           +4.62% / +0.59% | 5.72% (+33.07%) / 5.02% (+1.80%) |          7,615 |          $3,792.78 (-0.53%) |
| Feb 11 |           1,092 / 57 |                 2.73 / 19.50 |          -4.50% / +0.51% |                  5.63 / 39.19 |           -2.98% / +0.72% |  5.22% (-8.70%) / 5.14% (+2.45%) |          7,647 |          $3,798.49 (+0.15%) |
| Feb 12 |           1,097 / 48 |                 2.68 / 19.64 |          -1.75% / +0.74% |                  5.58 / 39.57 |           -0.86% / +0.97% | 4.38% (-16.17%) / 4.98% (-3.04%) |          7,726 |          $3,850.80 (+1.38%) |
| Feb 13 |           1,044 / 59 |                 2.61 / 19.28 |          -2.63% / -1.86% |                  5.26 / 39.05 |           -5.79% / -1.33% | 5.65% (+29.16%) / 5.03% (+0.86%) |          7,620 |          $3,798.53 (-1.36%) |
| Feb 14 |           1,120 / 56 |                 2.76 / 19.34 |          +5.93% / +0.35% |                  5.49 / 39.06 |           +4.35% / +0.02% | 5.00% (-11.53%) / 5.05% (+0.41%) |          7,668 |          $3,808.35 (+0.26%) |
| Feb 15 |           1,047 / 48 |                 2.72 / 19.14 |          -1.68% / -1.04% |                  5.28 / 38.60 |           -3.77% / -1.18% |  4.58% (-8.31%) / 4.98% (-1.40%) |          7,596 |          $3,794.96 (-0.35%) |
| Feb 16 |           1,099 / 58 |                 2.76 / 19.11 |          +1.57% / -0.17% |                  5.54 / 38.59 |           +4.85% / -0.02% | 5.28% (+15.12%) / 5.12% (+2.84%) |          7,601 |          $3,806.67 (+0.31%) |

---

## Does an Index on `generations.started` Help?

The current schema has no index on `generations.started`. To test whether adding one helps, we ran an isolated `-benchtime=100x` comparison on the fixed-seed 100k dataset across eight queries. Both runs executed `ANALYZE generations` before timing (index build took 45 ms; total setup was 3.17 s without vs. 3.18 s with).

| Query                      | Matched generations | No index | With index | Observation           |
| -------------------------- | ------------------: | -------: | ---------: | --------------------- |
| Totals by all, 90 days     |              98,899 |  0.249 s |    0.247 s | 0.7% faster           |
| Totals by all, 30 days     |              32,978 | 0.0869 s |   0.0866 s | 0.4% faster           |
| Totals by all, 15 days     |              16,496 | 0.0485 s |   0.0475 s | 1.9% faster           |
| Totals by all, 7 days      |               7,727 | 0.0291 s |   0.0235 s | 19.5% faster (5.7 ms) |
| Hourly by release, 90 days |              98,899 | 0.6796 s |   0.8529 s | 25.5% slower          |
| Hourly by release, 30 days |              32,978 | 0.2450 s |   0.2747 s | 12.1% slower          |
| Hourly by release, 15 days |              16,496 | 0.1221 s |   0.1411 s | 15.5% slower          |
| Hourly by release, 7 days  |               7,727 | 0.0642 s |   0.0713 s | 11.1% slower          |

**Interpretation:**

- In the earlier full-slice `10x` run, median totals went from 0.089 s to 0.079 s and hourly totals stayed flat at 0.134 s.
- In this focused `100x` run, totals were essentially flat except for a small 5.7 ms win at 7 days, while **every hourly-by-release query got 11–26% slower**.
- Without `EXPLAIN (ANALYZE, BUFFERS)`, we cannot confirm whether PostgreSQL chose an index scan that hurt join/sort performance on the hourly-by-release queries. Until those plans are inspected, there is not enough evidence to justify adding the index.

---

## Test Setup, Datasets, and Caveats

### Dataset Sizes and Matching Generations

All fixtures span 91 days (Jan 1 inclusive through Apr 1 exclusive).

| Dataset                    |     Total | Last 90 days | Last 30 days | Last 15 days | Last 7 days | Setup time |
| -------------------------- | --------: | -----------: | -----------: | -----------: | ----------: | ---------: |
| 100k fixed seed            |   100,000 |       98,899 |       32,978 |       16,496 |       7,727 |     3.45 s |
| 100k fixed seed with index |   100,000 |       98,899 |       32,978 |       16,496 |       7,727 |     3.27 s |
| 100k random seed           |   100,000 |       98,897 |       32,843 |       16,348 |       7,549 |     3.39 s |
| 1m fixed seed              | 1,000,000 |      989,028 |      329,657 |      164,540 |      77,208 |    28.27 s |

### Methodology Notes & Caveats

- **Timing scope:** Database creation, migration, seeding, `ANALYZE`, and generation-count queries all run outside the benchmark timer. `rows/op` counts aggregate rows returned and scanned by Go.
- **Fresh run:** SQL and handwritten combined benchmarks were rerun with `-benchtime=1x -count=1`; 1x timings are single observations and can vary with cache and host load. This run's 1m seed yielded 989,028 rows in 90 days and 329,657 in 30 days. The older repeated-run/index A/B results above are retained as historical comparisons, not represented as fresh repeats.
- **Warm vs. cold cache:** Configurations run sequentially on the same PostgreSQL instance, sharing host/DB caches. For cleaner A/B comparisons, warm queries outside the timer or randomize execution order; true cold-cache testing requires restarting PostgreSQL and clearing the OS page cache.

---

## Appendix: Representative Generated SQL

Each snippet shows one slice for its query family. Totals are abbreviated; the actual generated queries include all configured sums, averages, minima, and maxima. `$1` is the inclusive lookback start and `$2` is the exclusive end.

### Baseline Count (All Data)

```sql
SELECT COUNT(*) FROM generations;
```

### Totals by Agent (Last 30 Days)

```sql
SELECT a.id AS slice,
       COUNT(*) AS generations,
       SUM(g.input_tokens) AS input_tokens,
       AVG(g.input_tokens) AS avg_input_tokens,
       MIN(g.input_tokens) AS min_input_tokens,
       MAX(g.input_tokens) AS max_input_tokens
       -- other configured aggregate metrics
FROM generations g
LEFT JOIN releases r ON r.id = g.release_id
LEFT JOIN experiments e ON e.id = g.experiment_id
LEFT JOIN tasks t ON t.id = COALESCE(r.task_id, e.task_id)
LEFT JOIN agents a ON a.id = t.agent_id
LEFT JOIN models experiment_model ON experiment_model.id = e.model_id
WHERE g.started >= $1 AND g.started < $2
GROUP BY a.id;
```

### Hourly Totals by Release (Example: Last 7 Days)

```sql
SELECT DATE_TRUNC('hour', g.started) AS time_window,
       g.release_id AS slice,
       COUNT(*) AS generations
       -- other configured aggregate metrics
FROM generations g
LEFT JOIN releases r ON r.id = g.release_id
LEFT JOIN experiments e ON e.id = g.experiment_id
LEFT JOIN tasks t ON t.id = COALESCE(r.task_id, e.task_id)
LEFT JOIN agents a ON a.id = t.agent_id
LEFT JOIN models experiment_model ON experiment_model.id = e.model_id
WHERE g.started >= $1 AND g.started < $2
GROUP BY DATE_TRUNC('hour', g.started), g.release_id;
```

### Share of Input Tokens by Agent (Last 30 Days)

```sql
SELECT a.id AS slice,
       SUM(g.input_tokens) AS input_tokens,
       (SUM(g.input_tokens))::numeric /
           NULLIF(SUM(SUM(g.input_tokens)) OVER (), 0) AS share
FROM generations g
LEFT JOIN releases r ON r.id = g.release_id
LEFT JOIN experiments e ON e.id = g.experiment_id
LEFT JOIN tasks t ON t.id = COALESCE(r.task_id, e.task_id)
LEFT JOIN agents a ON a.id = t.agent_id
LEFT JOIN models experiment_model ON experiment_model.id = e.model_id
WHERE g.started >= $1 AND g.started < $2
GROUP BY a.id;
```

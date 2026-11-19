# Generation Metrics SQL Performance Report

## Executive Summary

**Is ad-hoc SQL fast enough?**
- **At 100k generations:** Yes for most interactive queries. Standard 30-day totals run in **80–170 ms**, and share queries run in **12–54 ms**.
- **At 1m generations:** Too slow for synchronous interactive endpoints without optimization or narrowing. Most 30-day aggregates take **1–3 s**, some daily/weekly slices reach **4–5 s**, and the combined daily-window query takes **~5.4 s**.
- **High-cardinality slices are a separate risk:** Grouping hourly by release over 90 days at 1m rows returns **262,108 rows** (~198 MB, 13.75M allocations) in **6.57 s**—unsuitable for a normal API response regardless of query tuning.

**Should we add an index on `generations.started`?**
- **Not yet.** The results at 100k are mixed:
  - **Combined daily-window query:** **14.3% faster** (327 ms → 280 ms over 100 runs).
  - **Totals by all:** Effectively unchanged for 15–90 days; **19.5% faster** (5.7 ms saved) for 7 days.
  - **Hourly by release:** **11–26% slower** across every lookback window (7 to 90 days).
- Because no execution plans were captured, we do not yet know *why* hourly-by-release regressed. Run `EXPLAIN (ANALYZE, BUFFERS)` on the targeted cases before deciding on an index.

---

## Query-Family Benchmarks

Each value below is the median `sec/op` across all slices in that query family (`-benchtime=10x`), with `(min–max)` in parentheses.

### Default 30-Day Lookback

| Query family    |            100k fixed |           100k random |                    1m |
| --------------- | --------------------: | --------------------: | --------------------: |
| Totals by slice | 0.090 s (0.082–0.122) | 0.117 s (0.102–0.229) | 1.287 s (0.796–1.958) |
| Hourly totals   | 0.134 s (0.112–0.226) | 0.166 s (0.146–0.258) | 2.007 s (1.830–2.481) |
| Daily totals    | 0.112 s (0.104–0.133) | 0.148 s (0.136–0.164) | 3.049 s (1.809–5.076) |
| Weekly totals   | 0.110 s (0.103–0.121) | 0.145 s (0.132–0.160) | 1.484 s (1.296–4.534) |
| Monthly totals  | 0.106 s (0.102–0.119) | 0.146 s (0.131–0.251) | 1.424 s (1.161–1.696) |
| Shares          | 0.020 s (0.012–0.041) | 0.027 s (0.021–0.054) | 0.177 s (0.111–0.259) |

### Lookback Window Comparison (90 / 30 / 15 / 7 Days)

Tested on two representative queries: unwindowed totals across all generations, and high-cardinality hourly totals by release.

| Lookback | 100k matched | Totals by all | Hourly by release | 1m matched | Totals by all | Hourly by release |
| -------- | -----------: | ------------: | ----------------: | ---------: | ------------: | ----------------: |
| 90 days  |       98,899 |       0.270 s |           0.911 s |    989,074 |       1.772 s |           6.565 s |
| 30 days  |       32,978 |       0.090 s |           0.226 s |    329,797 |       0.893 s |           2.481 s |
| 15 days  |       16,496 |       0.073 s |           0.155 s |    164,804 |       0.462 s |           1.119 s |
| 7 days   |        7,727 |       0.044 s |           0.088 s |     76,875 |       0.309 s |           0.589 s |

### Key Takeaways on Cardinality & Result Size

- **Unwindowed totals are scan-bound:** At 100k rows (30-day window), returning 1 row (all), 110 rows (by release), or 151 rows (by experiment) all took ~90 ms.
- **Hourly grouping explodes row counts and memory:** On fixed 100k (30 days), hourly-by-all returned 720 rows (0.112 s), hourly-by-task returned 17,215 rows (0.207 s), and hourly-by-release returned 26,550 rows (0.226 s, ~20 MB/op, 1.37M allocs/op). Widening to 90 days pushed hourly-by-release to 79,409 rows (0.911 s) at 100k and **262,108 rows** (6.565 s, ~198 MB/op, 13.75M allocs/op) at 1m.
- **Row count isn't the only bottleneck:** At 1m, daily totals by input modality took **5.076 s** while returning only 120 rows (~90 KB/op), pointing to scan, join, grouping, or cache effects rather than result transfer.

---

## Combined Daily-Window Query

This handwritten query returns **one row per calendar day** (91 rows across Jan 1–Apr 1) with:
- Generation and error counts, plus `SUM`/`AVG`/`MIN`/`MAX` for invocations, tool calls, tokens, latency (seconds), API/energy cost, and output length.
- Trailing 1-day and 7-day input/output token totals and error rates, with day-over-day percent changes.
- 7-day generation and API-cost trends.
- Zero-filled empty dates so row-based windows stay aligned to calendar days (`AVG`/`MIN`/`MAX` remain `NULL` on empty days).

### Scaling: 100k vs. 1m (Single-Run `-benchtime=1x`)

These one-shot runs on fresh disposable databases illustrate scaling (not directly comparable to `10x`/`100x` averages).

| Dataset                   | Matched generations |   Setup | Combined query | Rows/op |
| ------------------------- | ------------------: | ------: | -------------: | ------: |
| 100k fixed seed           |             100,000 |  3.13 s |       0.3266 s |      91 |
| 100k with `started` index |             100,000 |  3.05 s |       0.3125 s |      91 |
| 100k random seed          |             100,000 |  3.01 s |       0.3142 s |      91 |
| 1m fixed seed             |           1,000,000 | 21.70 s |        5.440 s |      91 |

Scaling from 100k to 1m (10x data) increased query time by **~16.7x** (0.327 s → 5.440 s; a prior standalone 1m run measured 5.668 s).

### 100k `started` Index A/B (`10x` and `100x`)

Both configurations used the same fixed seed and returned 91 rows/op. No-index ran first, followed by indexed.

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

| Dataset                   |     Total |    Last 90 days |    Last 30 days |    Last 15 days |   Last 7 days |    Setup time |
| ------------------------- | --------: | --------------: | --------------: | --------------: | ------------: | ------------: |
| 100k fixed seed           |   100,000 |          98,899 |          32,978 |          16,496 |         7,727 |        1.75 s |
| 100k random seed          |   100,000 |          98,900 |          33,289 |          16,759 |         7,952 |        1.90 s |
| 1m historical (two seeds) | 1,000,000 | 988,789–989,074 | 329,797–330,178 | 164,667–164,804 | 76,728–76,875 | 17.72–18.96 s |

### Methodology Notes & Caveats

- **Timing scope:** Database creation, migration, seeding, `ANALYZE`, and generation-count queries all run outside the benchmark timer. `rows/op` counts aggregate rows returned and scanned by Go.
- **Historical 1m split:** The original `10x` run was interrupted after completing both 100k configs and 36 of the 1m cases; a second run finished the remaining 106 1m cases. Because `oneMillionGenerations()` previously overrode the fixed seed with the current timestamp (now fixed), the two 1m runs used different seeds. Lookback row counts differed by <0.2%, so they are treated as comparable for trends, though not as paired same-seed measurements.
- **Warm vs. cold cache:** `-benchtime=10x` and `100x` average the first execution with subsequent repeats, and configs run sequentially on the same PostgreSQL instance (no-index first, indexed second), sharing host/DB caches. For cleaner A/B comparisons, warm queries outside the timer or randomize execution order; true cold-cache testing requires restarting PostgreSQL and clearing the OS page cache.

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

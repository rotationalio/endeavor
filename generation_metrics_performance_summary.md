# Generation Metrics SQL Performance Summary

Condensed from [`generation_metrics_performance_report.md`](./generation_metrics_performance_report.md). Timings below are fresh single-run benchmarks (`-benchtime=1x`); treat them as indicative, not multi-run averages.

## Bottom Line

- Count-all baseline: **6.25 ms at 100k** and **92.2 ms at 1m**.
- At 100k, 30-day query-family medians range from **17.7 ms (shares)** to **144 ms (hourly totals)**. At 1m, they range from **196 ms (shares)** to **2.02 s (hourly totals)**.
- The handwritten combined daily-window query took **326 ms at 100k** and **6.25 s at 1m** (19.2x slower on 10x data).
- The `started` index showed a **5.9% one-shot improvement** on the combined query. Results on generated queries were mixed and small; the prior 100x comparison is retained in the full report. No clear net win.

## Query-Family Benchmarks (30-day lookback)

Median across slices in each family. Percent increase compares query duration to the count-all baseline for that dataset.

| Query family         |      100k | Increase vs baseline |       1m | Increase vs baseline |
| -------------------- | --------: | -------------------: | -------: | -------------------: |
| Count all (baseline) | 0.00625 s |                    — | 0.0922 s |                    — |
| Totals by slice      |  0.0569 s |                +810% |  1.005 s |                +991% |
| Hourly totals        |   0.144 s |              +2,208% |  2.019 s |              +2,090% |
| Daily totals         |   0.118 s |              +1,790% |  1.983 s |              +2,052% |
| Weekly totals        |   0.112 s |              +1,687% |  1.780 s |              +1,831% |
| Monthly totals       |   0.123 s |              +1,859% |  1.612 s |              +1,649% |
| Shares               |  0.0177 s |                +183% |  0.196 s |                +112% |

### Representative Lookbacks (totals by all / hourly by release)

Percent increase is relative to count-all baseline: 6.25 ms (100k), 92.2 ms (1m).

| Window  | 100k records | Totals by all | Increase | Hourly by release | Increase | 1m records | Totals by all | Increase | Hourly by release | Increase |
| ------- | -----------: | ------------: | -------: | ----------------: | -------: | ---------: | ------------: | -------: | ----------------: | -------: |
| 90 days |       98,899 |       0.141 s |  +2,164% |           0.757 s | +12,013% |    989,028 |       1.757 s |  +1,806% |           6.744 s |  +7,218% |
| 30 days |       32,978 |      0.0517 s |    +727% |           0.219 s |  +3,395% |    329,657 |       0.606 s |    +558% |           2.258 s |  +2,350% |
| 15 days |       16,496 |      0.0497 s |    +694% |           0.115 s |  +1,741% |    164,540 |       0.681 s |    +639% |           1.023 s |  +1,010% |
| 7 days  |        7,727 |      0.0369 s |    +489% |          0.0633 s |    +913% |     77,208 |       0.425 s |    +362% |           0.586 s |    +536% |

At 1m, the 90-day hourly-by-release query returned **233,270 rows** (~176 MB) in **6.744 s**.

## Handwritten Combined Daily-Window Query (91 rows/op)

| Dataset               | Query time | Increase vs count-all baseline |
| --------------------- | ---------: | -----------------------------: |
| 100k fixed            |   0.3257 s |                        +5,109% |
| 100k fixed with index |   0.3064 s |                        +4,821% |
| 100k random           |   0.3132 s |                        +5,049% |
| 1m fixed              |    6.249 s |                        +6,682% |

10x data → **19.2x** query time. In the one-shot A/B, the index made the combined query **5.9% faster**.

## Record Counts by Window (100k vs 1m)

| Window  |   100k |      1m | Scale |
| ------- | -----: | ------: | ----: |
| 30 days | 32,978 | 329,657 | 10.0x |
| 7 days  |  7,727 |  77,208 | 10.0x |
| 1 day   | ~1,104 | ~11,030 |  ~10x |
| 1 hour  |    ~46 |    ~458 |  ~10x |

One-day/hour counts are estimates; daily/hourly grouping generally returns 24/720 calendar buckets per day/30 days, respectively.

For the older 100x index A/B and its mixed results, see the full report's index section.

## Caveats and Why This Is Still Useful

**Caveats:** These tests ran locally, so cloud latency may be faster or slower; the SQL is representative of desired windowing and aggregation, not final production SQL; and it was written as a practical benchmark by a non-specialist, so it may not be optimally shaped. The latest one-shot timings are also sensitive to cache and machine load.

**Still useful:** The setup provides a repeatable local baseline, shows how these query patterns scale from 100k to 1m rows, and exposes expensive/high-cardinality workloads. Use it to compare changes and prioritize investigation—not as a production latency guarantee or proof that the SQL is optimal. Validate final query plans and workload on representative cloud infrastructure.

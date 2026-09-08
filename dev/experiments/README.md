# Dynamic routing experiments

All experiments use the same `routes.Route` values: HTTP method, path, and response message.

- `dynamic_gin_routing`: builds a new Gin engine with one registered route per entry, then atomically swaps the engine on reload.
- `dynamic_gin_routing_rwmutex`: the same Gin engine-rebuild prototype using an `RWMutex` for the router pointer.
- `gin_dynamic_route`: keeps one Gin `/*route` wildcard and reloads by replacing the route list; requests linearly scan that list.
- `stdlib_mux_routing`: uses the Go 1.22+ `http.ServeMux` method/path patterns and atomically swaps the complete mux on reload.

## Run

Run tests:

```sh
go test ./dev/experiments/dynamic_gin_routing ./dev/experiments/dynamic_gin_routing_rwmutex ./dev/experiments/gin_dynamic_route ./dev/experiments/stdlib_mux_routing ./dev/experiments/pointer_swap ./dev/experiments/routes
```

Run all microbenchmarks, including init, reload, and request handling:

```sh
go test ./dev/experiments/dynamic_gin_routing -bench=. -benchmem
go test ./dev/experiments/dynamic_gin_routing_rwmutex -bench=. -benchmem
go test ./dev/experiments/gin_dynamic_route -bench=. -benchmem
go test ./dev/experiments/stdlib_mux_routing -bench=. -benchmem
go test ./dev/experiments/pointer_swap -bench=. -benchmem
```

All routing benchmarks use 100 routes and request `/route-99` for the handling case. These are medians of five runs with `-benchtime=200ms` on an Apple M2. Each `x` comparison is normalized per column, with the fastest implementation shown as `1.0x`.

| Implementation               |         Init | Init vs fastest |        Reload | Reload vs fastest |      Handle | Handle vs fastest |
| ---------------------------- | -----------: | --------------: | ------------: | ----------------: | ----------: | ----------------: |
| Gin engine rebuild (RWMutex) | 32,607 ns/op |           13.2x |  33,970 ns/op |          1,425.5x | 596.5 ns/op |              2.8x |
| Gin engine atomic swap       | 31,519 ns/op |           12.8x |  29,769 ns/op |          1,249.2x | 488.8 ns/op |              2.3x |
| Gin `/*route` wildcard       |  2,464 ns/op |            1.0x |   23.83 ns/op |              1.0x | 1,186 ns/op |              5.5x |
| stdlib atomic mux            | 99,103 ns/op |           40.2x | 102,678 ns/op |          4,308.8x | 214.3 ns/op |              1.0x |

### Ten-run averages

These are new arithmetic averages from 10 runs with `-benchtime=200ms`; the historical five-run medians above are retained for comparison.

| Implementation            |            Init | Init vs fastest |          Reload | Reload vs fastest |       Handle | Handle vs fastest |
| ------------------------- | --------------: | --------------: | --------------: | ----------------: | -----------: | ----------------: |
| Gin engine RWMutex copy   | 28,191.60 ns/op |           13.4x | 28,101.30 ns/op |          1,369.5x | 474.24 ns/op |              2.7x |
| Gin engine atomic pointer | 28,518.80 ns/op |           13.5x | 27,948.00 ns/op |          1,362.0x | 462.46 ns/op |              2.7x |
| Gin `/*route` wildcard    |  2,109.10 ns/op |            1.0x |     20.52 ns/op |              1.0x | 940.28 ns/op |              5.4x |
| stdlib atomic mux         | 90,336.50 ns/op |           42.8x | 87,149.50 ns/op |          4,247.1x | 174.54 ns/op |              1.0x |

### Pointer swap comparison

This is a deliberately high-contention stress benchmark, not a one-swap primitive comparison. It uses 8 parallel benchmark workers; each operation performs 1,000 pointer reads followed by one swap, and every worker also swaps the shared pointer. The RWMutex version takes `RLock`/`RUnlock` for every read, while the atomic version performs lock-free loads. Values are arithmetic averages from 10 runs.

| Synchronization  |      Average | Compared with fastest |
| ---------------- | -----------: | --------------------: |
| `atomic.Pointer` | 120.05 ns/op |                  1.0x |
| `sync.RWMutex`   | 51,167 ns/op |                426.2x |

### Direct one-operation comparison

This comparison uses the same `RunParallel` setup for both implementations and performs exactly one logical operation per benchmark iteration. These are arithmetic averages from 10 runs.

| Operation | `atomic.Pointer` | `sync.RWMutex` | RWMutex vs atomic |
| --------- | ---------------: | -------------: | ----------------: |
| Load      |       0.37 ns/op |    81.35 ns/op |            219.9x |
| Store     |       9.05 ns/op |   105.51 ns/op |             11.7x |

The larger load ratio is the direct cost of taking a contended reader lock on every read; it should not be applied to the full HTTP handler, where routing and response work dominate.

## Full workload collection

For a fresh comparison log, run:

```sh
sh ./dev/experiments/run_workloads.sh
```

This runs the synchronized contention suite first (`5 x 60s`), followed by independent runs for each implementation (`3 x 60s` each). The raw output is written to `dev/experiments/workload-results.log`; event logging is disabled so the file contains only workload reports.

The runner uses the same reload count and worker count in every mode. It also gates the concurrent child processes to the same future start timestamp.

### Individual workload details

`TestWorkload` is opt-in and defaults to a one-minute run with five `POST /_reload` calls distributed throughout the run and four workers per `GOMAXPROCS` CPU. Workers continuously send `GET /route-99` requests while reload requests execute. Each implementation is run independently.

```sh
RUN_ROUTE_WORKLOAD=1 \
  ROUTE_WORKLOAD_EVENT_LOG=dynamic-gin-routing-events.jsonl \
  go test -v ./dev/experiments/dynamic_gin_routing -run '^TestWorkload$' -count=1

RUN_ROUTE_WORKLOAD=1 \
  ROUTE_WORKLOAD_EVENT_LOG=dynamic-gin-routing-rwmutex-events.jsonl \
  go test -v ./dev/experiments/dynamic_gin_routing_rwmutex -run '^TestWorkload$' -count=1

RUN_ROUTE_WORKLOAD=1 \
  ROUTE_WORKLOAD_EVENT_LOG=gin-dynamic-route-events.jsonl \
  go test -v ./dev/experiments/gin_dynamic_route -run '^TestWorkload$' -count=1

RUN_ROUTE_WORKLOAD=1 \
  ROUTE_WORKLOAD_EVENT_LOG=stdlib-mux-routing-events.jsonl \
  go test -v ./dev/experiments/stdlib_mux_routing -run '^TestWorkload$' -count=1
```

The following is a historical single-run workload snapshot retained for comparison. It used 60 seconds, 32 workers, 5 reloads, and zero errors. Request latency comparisons are lower-is-better; the fastest value in each comparison column is `1.0x`.

| Implementation               |   Requests | Requests/sec | All p50 | All p95 |  All p99 | All p99 vs fastest | During reload p99 | During reload vs fastest | After reload p99 | After reload vs fastest | Reload API median | Reload vs fastest |
| ---------------------------- | ---------: | -----------: | ------: | ------: | -------: | -----------------: | ----------------: | -----------------------: | ---------------: | ----------------------: | ----------------: | ----------------: |
| Gin engine rebuild (RWMutex) | 25,205,993 |      420,100 |     1µs | 4.861µs | 48.019µs |              14.4x |         137.780µs |                    16.6x |         58.000µs |                    9.4x |             944µs |              1.0x |
| Gin engine atomic swap       | 26,055,206 |      434,253 |     1µs | 3.691µs | 37.456µs |              11.2x |         161.548µs |                    19.5x |         36.356µs |                    5.9x |           1.823ms |              1.9x |
| Gin `/*route` wildcard       | 28,491,206 |      474,854 | 1.294µs | 4.958µs | 39.757µs |              11.9x |         130.754µs |                    15.8x |         40.960µs |                    6.6x |           1.749ms |              1.9x |
| stdlib atomic mux            | 30,503,527 |      508,392 |     1µs |     1µs |  3.346µs |               1.0x |           8.289µs |                     1.0x |          6.161µs |                    1.0x |           1.455ms |              1.5x |

The workload also prints max latency and every reload API duration. Override `ROUTE_WORKLOAD_DURATION`, `ROUTE_WORKLOAD_RELOADS`, `ROUTE_WORKLOAD_WORKERS`, or `ROUTE_WORKLOAD_RELOAD_WINDOW` for shorter experiments.

### Same-start contention runner

Run all four routing implementations together for three 20-second trials. The runner launches separate `go test` processes, gives them the same future start timestamp, and disables event-log writes so the processes compete only for the machine resources:

```sh
go run ./dev/experiments/combined_workload
```

Each trial prints one report per implementation. The runner uses five reloads and four workers per `GOMAXPROCS` CPU.

When `ROUTE_WORKLOAD_EVENT_LOG` is set, every request and reload API call is written as one JSON object per line with `type`, `worker`, `start_unix_nano`, `end_unix_nano`, and `status`. Worker event buffers are independent and are written after the run, so request handling is not serialized by a shared event log lock.

## Performance report — clanker slop analysis

### Scope and caveats

This report was generated from `workload-results.log` after the run was stopped manually. The synchronized suite is complete: 5 trials, 60 seconds each, all four implementations, 32 workers, and 5 reloads per trial. The independent suite has 3 trials each for the two Gin engine variants and the Gin wildcard variant, but only 1 completed trial for the stdlib mux; its independent row is therefore informational and not a stable comparison. All completed runs had zero request and reload errors.

The workload numbers below are arithmetic means of each trial's request counts, requests/sec, and reported latency percentiles. A mean of p99 values is not a pooled p99. Reload median is the median of all recorded reload API durations in that suite. The concurrent suite intentionally makes the implementations compete for the same machine, and its request counts varied substantially between trials, so it is useful for observing contention but not for precise isolated throughput ranking. Event logging was disabled, so this file cannot attribute individual request start/end times to particular reloads.

### Synchronized contention suite

The `x` columns are lower-is-better latency ratios or, for requests/sec, fastest throughput divided by the implementation's throughput. The fastest observed value in each column is `1.0x`.

| Implementation               | Trials | Avg requests/sec |   All p99 | All p99 x | During reload p99 | During reload x | After reload p99 | After reload x | Reload median (all calls) | Reload x |
| ---------------------------- | -----: | ---------------: | --------: | --------: | ----------------: | --------------: | ---------------: | -------------: | ------------------------: | -------: |
| Gin engine atomic swap       |      5 |          265,017 | 11.907 µs |     3.70x |         14.253 µs |           4.49x |        12.981 µs |          3.96x |                  1.139 ms |    1.00x |
| Gin engine rebuild (RWMutex) |      5 |          266,681 | 12.000 µs |     3.73x |         20.003 µs |           6.30x |        12.507 µs |          3.82x |                  3.076 ms |    2.70x |
| Gin `/*route` wildcard       |      5 |          236,971 | 17.637 µs |     5.48x |         55.617 µs |          17.52x |        17.663 µs |          5.39x |                  1.155 ms |    1.01x |
| stdlib atomic mux            |      5 |          313,441 |  3.221 µs |     1.00x |          3.175 µs |           1.00x |         3.275 µs |          1.00x |                  1.589 ms |    1.40x |

The synchronized run is noisy: for example, Gin atomic handled 9.8M requests in one trial and 21.2M in another. The stdlib mux remained the fastest in this particular shared run, while the wildcard was the slowest of the four on both throughput and request latency. These results should not be treated as a controlled single-process benchmark.

### Independent suite: completed portion

| Implementation               | Completed trials | Avg requests/sec |   All p99 | During reload p99 | After reload p99 | Reload median (all calls) |
| ---------------------------- | ---------------: | ---------------: | --------: | ----------------: | ---------------: | ------------------------: |
| Gin engine rebuild (RWMutex) |                3 |          632,426 | 62.810 µs |         87.646 µs |        65.204 µs |                  0.796 ms |
| Gin engine atomic swap       |                3 |          620,276 | 65.141 µs |        109.527 µs |        68.531 µs |                  0.594 ms |
| Gin `/*route` wildcard       |                3 |          560,717 | 79.684 µs |        329.217 µs |        76.660 µs |                  0.490 ms |
| stdlib atomic mux            |               1* |          736,150 |  4.235 µs |          4.319 µs |         4.319 µs |                  0.923 ms |

`*` The stdlib row is one trial only because the run was stopped during its second trial. Do not use it as a three-trial average.

For the three implementations with complete independent data, the RWMutex and atomic Gin engine variants were close in throughput, while the wildcard handled about 11% fewer requests/sec than the RWMutex variant and had a higher p99. Its reload median was lower, but the saving was small compared with the per-request routing cost at this workload rate.

### Direct request/reload mix benchmark

This benchmark uses 100 routes and requests `/route-99`. Each benchmark iteration handles one request and then directly reloads the routes after every `N`th request. The reload remains inside the timed interval, so the result is the combined request/reload cost. The benchmark is intentionally single-threaded; it measures frequency tradeoffs, not concurrent request overlap.

Run the full six-interval matrix with three 10-second samples per interval:

```sh
sh ./dev/experiments/run_gin_contention.sh
```

The lower four intervals were run for both implementations. The larger intervals were run only for atomic Gin, as the wildcard's request cost is not expected to change materially once reloads become rare.

|                Reload every | Atomic Gin mean |             Wildcard mean | Faster implementation |          Relative result |
| --------------------------: | --------------: | ------------------------: | --------------------- | -----------------------: |
|                 16 requests |  3,256.67 ns/op |            1,223.33 ns/op | Wildcard              |   Atomic is 2.66x slower |
|                 32 requests |  2,299.33 ns/op |            1,255.00 ns/op | Wildcard              |   Atomic is 1.83x slower |
|                 64 requests |  1,488.67 ns/op |            1,313.67 ns/op | Wildcard              |   Atomic is 1.13x slower |
|                128 requests |  1,150.00 ns/op |            1,204.00 ns/op | Atomic                | Wildcard is 1.05x slower |
|              1,024 requests |    508.47 ns/op | assumed 1,200–1,300 ns/op | Atomic*               |  Atomic ~2.4–2.6x faster |
| 1,048,576 requests (`2^20`) |    478.43 ns/op | assumed 1,200–1,300 ns/op | Atomic*               |  Atomic ~2.5–2.7x faster |

`*` The wildcard high-frequency values are assumed to remain near `1,200–1,300 ns/op`, based on its measured 16–128-request results. The previous `2^24` experiment was discarded as too sparse: a 10-second run saw zero or one reload. The replacement `2^20` runs reported `470.8`, `472.3`, and `492.2 ns/op`, averaging `478.43 ns/op`, with roughly 24 reloads per sample.

The reload allocations explain the shape of the atomic results: atomic Gin averaged 69 allocations/op at every 16 requests, 16 allocations/op at every 128 requests, and 9 allocations/op at every 1,024 requests. Wildcard stayed at 9 allocations/op because it replaces the route slice instead of rebuilding a Gin engine.

### Reload-frequency break-even from the direct mix

The direct measurements put the crossover between 64 and 128 requests per reload:

```text
D(N) = atomic_cost(N) - wildcard_cost(N)

D(64)  = 1,488.67 - 1,313.67 = +175.00 ns
D(128) = 1,150.00 - 1,204.00 =  -54.00 ns
```

A positive `D` means wildcard is faster; a negative `D` means atomic is faster. Interpolating between those points against reload frequency (`1/N`) gives:

```text
x64  = 1 / 64
x128 = 1 / 128
xbreak_even = x128 + 54 / (175 + 54) * (x64 - x128)
             = approximately 0.00965 reloads/request
Nbreak_even = 1 / xbreak_even
             = approximately 104 requests/reload
```

The safe conclusion is therefore a range, not a precise threshold: **wildcard is favored when reloading about every 64 requests or more frequently; atomic Gin is favored by about every 128 requests and clearly favored at 1,024 or `2^20` requests per reload.** Using the assumed wildcard range, atomic is about 2.4–2.6x faster at 1,024 requests/reload and 2.5–2.7x faster at `2^20`. The crossover is roughly 100 requests/reload in this direct mixed benchmark.

This is a better estimate for the requested frequency question than the earlier isolated `58–60 requests/reload` calculation because it includes the actual request/reload loop and allocation behavior. It is still not a production capacity claim: it does not include real network traffic and does not run reloads concurrently with independent request goroutines. The broad result is clear for this prototype: the wildcard wins only when reloads are very frequent; for realistic route reload rates, rebuilding and atomically swapping the Gin engine preserves faster request handling.

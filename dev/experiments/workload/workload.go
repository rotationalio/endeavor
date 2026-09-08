package workload

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Config controls a workload run. Values can also be supplied through ConfigFromEnv.
type Config struct {
	Duration        time.Duration
	Reloads         int
	Workers         int
	ReloadWindow    time.Duration
	Path            string
	ReloadPath      string
	EventLog        string
	StartAtUnixNano int64
}

// ConfigFromEnv returns the default workload configuration, with optional overrides.
func ConfigFromEnv() Config {
	config := Config{
		Duration:     time.Minute,
		Reloads:      5,
		Workers:      runtime.GOMAXPROCS(0) * 4,
		ReloadWindow: 250 * time.Millisecond,
		Path:         "/route-99",
		ReloadPath:   "/_reload",
	}

	if value, ok := os.LookupEnv("ROUTE_WORKLOAD_DURATION"); ok {
		if duration, err := time.ParseDuration(value); err == nil {
			config.Duration = duration
		}
	}
	if value, ok := os.LookupEnv("ROUTE_WORKLOAD_RELOADS"); ok {
		if reloads, err := strconv.Atoi(value); err == nil {
			config.Reloads = reloads
		}
	}
	if value, ok := os.LookupEnv("ROUTE_WORKLOAD_WORKERS"); ok {
		if workers, err := strconv.Atoi(value); err == nil {
			config.Workers = workers
		}
	}
	if value, ok := os.LookupEnv("ROUTE_WORKLOAD_RELOAD_WINDOW"); ok {
		if duration, err := time.ParseDuration(value); err == nil {
			config.ReloadWindow = duration
		}
	}
	if value, ok := os.LookupEnv("ROUTE_WORKLOAD_PATH"); ok {
		config.Path = value
	}
	if value, ok := os.LookupEnv("ROUTE_WORKLOAD_RELOAD_PATH"); ok {
		config.ReloadPath = value
	}
	if value, ok := os.LookupEnv("ROUTE_WORKLOAD_EVENT_LOG"); ok && value != "off" {
		config.EventLog = value
	}
	if value, ok := os.LookupEnv("ROUTE_WORKLOAD_START_AT_UNIX_NANO"); ok {
		if startAt, err := strconv.ParseInt(value, 10, 64); err == nil {
			config.StartAtUnixNano = startAt
		}
	}

	return config
}

// Event records the handler interval for one request or reload API call.
type Event struct {
	Type      string `json:"type"`
	Worker    int    `json:"worker"`
	StartUnix int64  `json:"start_unix_nano"`
	EndUnix   int64  `json:"end_unix_nano"`
	Status    int    `json:"status"`
}

// Report contains request latency and reload measurements from one run.
type Report struct {
	Config          Config
	Requests        uint64
	Errors          uint64
	ReloadRequests  uint64
	ReloadErrors    uint64
	Latency         Summary
	DuringReload    Summary
	AfterReload     Summary
	ReloadDurations []time.Duration
	Events          uint64
	EventLog        string
	EventLogError   error
}

// Run hammers handler while periodically calling its reload API.
func Run(handler http.Handler, reloadBody []byte, config Config) Report {
	config = withDefaults(config)
	if config.StartAtUnixNano > 0 {
		if wait := time.Until(time.Unix(0, config.StartAtUnixNano)); wait > 0 {
			time.Sleep(wait)
		}
	}
	recordEvents := config.EventLog != ""
	workers := make([]workerStats, config.Workers)
	for i := range workers {
		workers[i] = newWorkerStats(recordEvents, i)
	}

	var reloadInProgress atomic.Bool
	var lastReload atomic.Int64
	done := make(chan struct{})
	var workersDone sync.WaitGroup

	for i := range workers {
		workersDone.Add(1)
		go func(stats *workerStats) {
			defer workersDone.Done()
			for {
				select {
				case <-done:
					return
				default:
				}

				duringReload := reloadInProgress.Load()
				lastReloadAt := lastReload.Load()
				afterReload := lastReloadAt != 0 && time.Since(time.Unix(0, lastReloadAt)) < config.ReloadWindow

				request := httptest.NewRequest(http.MethodGet, config.Path, nil)
				recorder := httptest.NewRecorder()
				started := time.Now()
				handler.ServeHTTP(recorder, request)
				ended := time.Now()

				stats.observe(ended.Sub(started), duringReload, afterReload, recorder.Code != http.StatusOK)
				if recordEvents {
					stats.events = append(stats.events, Event{
						Type:      "request",
						Worker:    stats.worker,
						StartUnix: started.UnixNano(),
						EndUnix:   ended.UnixNano(),
						Status:    recorder.Code,
					})
				}
			}
		}(&workers[i])
	}

	reloadEvents := make([]Event, 0, config.Reloads)
	durationTimer := time.NewTimer(config.Duration)
	reloadInterval := config.Duration / time.Duration(config.Reloads+1)
	if reloadInterval <= 0 {
		reloadInterval = time.Nanosecond
	}
	reloadTicker := time.NewTicker(reloadInterval)

	finish := func() Report {
		close(done)
		workersDone.Wait()
		return buildReport(config, workers, reloadEvents)
	}

	for i := 0; i < config.Reloads; i++ {
		select {
		case <-reloadTicker.C:
			reloadInProgress.Store(true)
			request := httptest.NewRequest(http.MethodPost, config.ReloadPath, bytes.NewReader(reloadBody))
			recorder := httptest.NewRecorder()
			started := time.Now()
			handler.ServeHTTP(recorder, request)
			ended := time.Now()
			reloadInProgress.Store(false)
			lastReload.Store(ended.UnixNano())

			reloadEvents = append(reloadEvents, Event{
				Type:      "reload_api",
				Worker:    -1,
				StartUnix: started.UnixNano(),
				EndUnix:   ended.UnixNano(),
				Status:    recorder.Code,
			})
		case <-durationTimer.C:
			reloadTicker.Stop()
			return finish()
		}
	}

	reloadTicker.Stop()
	<-durationTimer.C
	return finish()
}

func withDefaults(config Config) Config {
	defaults := ConfigFromEnv()
	if config.Duration <= 0 {
		config.Duration = defaults.Duration
	}
	if config.Reloads < 0 {
		config.Reloads = defaults.Reloads
	}
	if config.Workers <= 0 {
		config.Workers = defaults.Workers
	}
	if config.ReloadWindow <= 0 {
		config.ReloadWindow = defaults.ReloadWindow
	}
	if config.Path == "" {
		config.Path = defaults.Path
	}
	if config.ReloadPath == "" {
		config.ReloadPath = defaults.ReloadPath
	}
	if config.EventLog == "" {
		config.EventLog = defaults.EventLog
	}
	if config.Reloads < 0 {
		config.Reloads = 0
	}
	if config.Workers < 1 {
		config.Workers = 1
	}
	return config
}

type workerStats struct {
	worker       int
	requests     uint64
	errors       uint64
	latency      histogram
	duringReload histogram
	afterReload  histogram
	events       []Event
}

func newWorkerStats(recordEvents bool, worker int) workerStats {
	stats := workerStats{
		worker:       worker,
		latency:      newHistogram(),
		duringReload: newHistogram(),
		afterReload:  newHistogram(),
	}
	if recordEvents {
		stats.events = make([]Event, 0, 1024)
	}
	return stats
}

func (s *workerStats) observe(elapsed time.Duration, duringReload, afterReload, failed bool) {
	s.requests++
	if failed {
		s.errors++
	}
	s.latency.observe(elapsed)
	if duringReload {
		s.duringReload.observe(elapsed)
	}
	if afterReload {
		s.afterReload.observe(elapsed)
	}
}

func buildReport(config Config, workers []workerStats, reloadEvents []Event) Report {
	all := newHistogram()
	duringReload := newHistogram()
	afterReload := newHistogram()
	var requests, errors uint64

	for _, worker := range workers {
		requests += worker.requests
		errors += worker.errors
		all.merge(worker.latency)
		duringReload.merge(worker.duringReload)
		afterReload.merge(worker.afterReload)
	}

	report := Report{
		Config:          config,
		Requests:        requests,
		Errors:          errors,
		ReloadRequests:  uint64(len(reloadEvents)),
		Latency:         all.summary(),
		DuringReload:    duringReload.summary(),
		AfterReload:     afterReload.summary(),
		ReloadDurations: make([]time.Duration, 0, len(reloadEvents)),
		EventLog:        config.EventLog,
	}
	for _, event := range reloadEvents {
		report.ReloadDurations = append(report.ReloadDurations, time.Duration(event.EndUnix-event.StartUnix))
		if event.Status != http.StatusNoContent {
			report.ReloadErrors++
		}
	}

	if config.EventLog != "" {
		report.Events, report.EventLogError = writeEventLog(config.EventLog, workers, reloadEvents)
	}
	return report
}

// String formats a report as a compact, copyable workload result.
func (r Report) String() string {
	var output strings.Builder
	fmt.Fprintf(&output, "workload: %s, workers=%d, reloads=%d, path=%s\n", r.Config.Duration, r.Config.Workers, r.ReloadRequests, r.Config.Path)
	fmt.Fprintf(&output, "requests: %d, errors=%d\n", r.Requests, r.Errors)
	fmt.Fprintf(&output, "reload API: %d, errors=%d\n", r.ReloadRequests, r.ReloadErrors)
	if r.EventLog != "" {
		fmt.Fprintf(&output, "events: %d, log=%s\n", r.Events, r.EventLog)
		if r.EventLogError != nil {
			fmt.Fprintf(&output, "event log error: %v\n", r.EventLogError)
		}
	}
	output.WriteString("\n")
	output.WriteString("sample              count       p50       p95       p99       max\n")
	output.WriteString("all                 ")
	output.WriteString(r.Latency.format())
	output.WriteString("\nduring reload      ")
	output.WriteString(r.DuringReload.format())
	output.WriteString("\nafter reload window ")
	output.WriteString(r.AfterReload.format())
	output.WriteString("\n")

	if len(r.ReloadDurations) > 0 {
		output.WriteString("reload API durations: ")
		for i, duration := range r.ReloadDurations {
			if i > 0 {
				output.WriteString(", ")
			}
			output.WriteString(duration.String())
		}
		output.WriteString("\n")
	}

	return output.String()
}

func writeEventLog(path string, workers []workerStats, reloadEvents []Event) (uint64, error) {
	file, err := os.Create(path)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	encoder := json.NewEncoder(writer)
	var events uint64
	for _, worker := range workers {
		for _, event := range worker.events {
			if err := encoder.Encode(event); err != nil {
				return events, err
			}
			events++
		}
	}
	for _, event := range reloadEvents {
		if err := encoder.Encode(event); err != nil {
			return events, err
		}
		events++
	}
	return events, writer.Flush()
}

type Summary struct {
	Count uint64
	P50   time.Duration
	P95   time.Duration
	P99   time.Duration
	Max   time.Duration
}

func (s Summary) format() string {
	if s.Count == 0 {
		return fmt.Sprintf("%8d %9s %9s %9s %9s", 0, "-", "-", "-", "-")
	}
	return fmt.Sprintf("%8d %9s %9s %9s %9s", s.Count, s.P50, s.P95, s.P99, s.Max)
}

type histogram struct {
	count   uint64
	max     time.Duration
	buckets []uint64
}

func newHistogram() histogram {
	return histogram{buckets: make([]uint64, len(latencyBounds)+1)}
}

func (h *histogram) observe(value time.Duration) {
	h.count++
	if value > h.max {
		h.max = value
	}
	index := sort.Search(len(latencyBounds), func(i int) bool {
		return value <= latencyBounds[i]
	})
	h.buckets[index]++
}

func (h *histogram) merge(other histogram) {
	h.count += other.count
	if other.max > h.max {
		h.max = other.max
	}
	for i := range h.buckets {
		h.buckets[i] += other.buckets[i]
	}
}

func (h histogram) summary() Summary {
	return Summary{
		Count: h.count,
		P50:   h.quantile(0.50),
		P95:   h.quantile(0.95),
		P99:   h.quantile(0.99),
		Max:   h.max,
	}
}

func (h histogram) quantile(percentile float64) time.Duration {
	if h.count == 0 {
		return 0
	}
	rank := uint64(float64(h.count) * percentile)
	if rank == 0 {
		rank = 1
	}

	var seen uint64
	for i, count := range h.buckets {
		seen += count
		if seen >= rank {
			if i < len(latencyBounds) {
				return latencyBounds[i]
			}
			return h.max
		}
	}
	return h.max
}

var latencyBounds = makeLatencyBounds()

func makeLatencyBounds() []time.Duration {
	bounds := make([]time.Duration, 0, 2000)
	for value := time.Microsecond; value < 30*time.Second; {
		bounds = append(bounds, value)
		next := value + value/100
		if next <= value {
			next = value + time.Nanosecond
		}
		value = next
	}
	return append(bounds, 30*time.Second)
}

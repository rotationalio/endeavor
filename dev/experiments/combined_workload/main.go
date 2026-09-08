package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type implementation struct {
	name        string
	packagePath string
}

type result struct {
	name string
	out  string
	err  error
}

var implementations = []implementation{
	{name: "gin-atomic", packagePath: "./dev/experiments/dynamic_gin_routing"},
	{name: "gin-rwmutex", packagePath: "./dev/experiments/dynamic_gin_routing_rwmutex"},
	{name: "gin-wildcard", packagePath: "./dev/experiments/gin_dynamic_route"},
	{name: "stdlib-mux", packagePath: "./dev/experiments/stdlib_mux_routing"},
}

func main() {
	root, err := os.Getwd()
	if err != nil {
		panic(err)
	}

	workers := strconv.Itoa(runtime.GOMAXPROCS(0) * 4)
	trials := envInt("COMBINED_WORKLOAD_TRIALS", 3)
	duration := envDuration("COMBINED_WORKLOAD_DURATION", 60*time.Second)
	reloads := envInt("COMBINED_WORKLOAD_RELOADS", 5)
	failed := false
	for trial := 1; trial <= trials; trial++ {
		results := runTrial(root, trial, workers, duration, reloads)
		for _, item := range results {
			fmt.Printf("\n=== trial %d: %s ===\n%s", trial, item.name, item.out)
			if item.err != nil {
				fmt.Printf("command error: %v\n", item.err)
				failed = true
			}
		}
	}

	if failed {
		os.Exit(1)
	}
}

func runTrial(root string, trial int, workers string, duration time.Duration, reloads int) []result {
	gate := time.Now().Add(5 * time.Second).UnixNano()
	results := make(chan result, len(implementations))
	var group sync.WaitGroup

	for _, implementation := range implementations {
		group.Go(func() {
			command := exec.Command(
				"go",
				"test",
				"-v",
				implementation.packagePath,
				"-run",
				"^TestWorkload$",
				"-count=1",
			)
			command.Dir = root
			command.Env = setEnv(os.Environ(), map[string]string{
				"RUN_ROUTE_WORKLOAD":                "1",
				"ROUTE_WORKLOAD_DURATION":           duration.String(),
				"ROUTE_WORKLOAD_RELOADS":            strconv.Itoa(reloads),
				"ROUTE_WORKLOAD_WORKERS":            workers,
				"ROUTE_WORKLOAD_START_AT_UNIX_NANO": strconv.FormatInt(gate, 10),
				"ROUTE_WORKLOAD_EVENT_LOG":          "off",
			})

			var output bytes.Buffer
			command.Stdout = &output
			command.Stderr = &output
			err := command.Run()
			results <- result{name: implementation.name, out: output.String(), err: err}
		})
	}

	group.Wait()
	close(results)

	ordered := make([]result, 0, len(implementations))
	for item := range results {
		ordered = append(ordered, item)
	}
	sort.Slice(ordered, func(i, j int) bool {
		return ordered[i].name < ordered[j].name
	})
	_ = trial
	return ordered
}

func envInt(name string, fallback int) int {
	value, err := strconv.Atoi(os.Getenv(name))
	if err != nil || value < 1 {
		return fallback
	}
	return value
}

func envDuration(name string, fallback time.Duration) time.Duration {
	value, err := time.ParseDuration(os.Getenv(name))
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}

func setEnv(environment []string, values map[string]string) []string {
	result := make([]string, 0, len(environment)+len(values))
	for _, entry := range environment {
		key, _, _ := strings.Cut(entry, "=")
		if _, replace := values[key]; !replace {
			result = append(result, entry)
		}
	}
	for key, value := range values {
		result = append(result, key+"="+value)
	}
	return result
}

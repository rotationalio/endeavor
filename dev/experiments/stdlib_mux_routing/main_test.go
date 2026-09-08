package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	experimentroutes "go.rtnl.ai/endeavor/dev/experiments/routes"
	experimentworkload "go.rtnl.ai/endeavor/dev/experiments/workload"
)

func TestDynamicMuxEngine(t *testing.T) {
	engine := NewDynamicMuxEngine([]Route{{
		Method:  http.MethodGet,
		Path:    "/hello",
		Message: "hello",
	}})

	request := httptest.NewRequest(http.MethodGet, "/hello", nil)
	recorder := httptest.NewRecorder()
	engine.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, recorder.Code)
	}
	if recorder.Body.String() != "hello" {
		t.Fatalf("expected hello, got %q", recorder.Body.String())
	}
}

func BenchmarkDynamicMuxEngineInit(b *testing.B) {
	routes := experimentroutes.BenchmarkRoutes(100)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = NewDynamicMuxEngine(routes)
	}
}

func BenchmarkDynamicMuxEngineReload(b *testing.B) {
	routes := experimentroutes.BenchmarkRoutes(100)
	engine := NewDynamicMuxEngine(routes)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		engine.Reload(routes)
	}
}

func TestWorkload(t *testing.T) {
	if os.Getenv("RUN_ROUTE_WORKLOAD") != "1" {
		t.Skip("set RUN_ROUTE_WORKLOAD=1 to run the long workload")
	}

	routes := experimentroutes.BenchmarkRoutes(100)
	reloadBody, _ := json.Marshal(routes)
	engine := NewDynamicMuxEngine(routes)
	config := experimentworkload.ConfigFromEnv()
	if config.EventLog == "" && os.Getenv("ROUTE_WORKLOAD_EVENT_LOG") != "off" {
		config.EventLog = "stdlib-mux-routing-events.jsonl"
	}
	report := experimentworkload.Run(engine, reloadBody, config)
	t.Log("\n" + report.String())
}

func BenchmarkDynamicMuxEngineHandle(b *testing.B) {
	engine := NewDynamicMuxEngine(experimentroutes.BenchmarkRoutes(100))
	request := httptest.NewRequest(http.MethodGet, "/route-99", nil)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		recorder := httptest.NewRecorder()
		engine.ServeHTTP(recorder, request)
		if recorder.Code != http.StatusOK {
			b.Fatal(recorder.Code)
		}
	}
}

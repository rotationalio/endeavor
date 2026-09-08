package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	experimentroutes "go.rtnl.ai/endeavor/dev/experiments/routes"
	experimentworkload "go.rtnl.ai/endeavor/dev/experiments/workload"
)

func init() {
	gin.SetMode(gin.ReleaseMode)
}

func TestDynamicRouteEngine(t *testing.T) {
	engine := NewDynamicRouteEngine([]Route{{Method: http.MethodGet, Path: "/hello", Message: "hello"}})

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

func BenchmarkDynamicRouteEngineInit(b *testing.B) {
	routes := experimentroutes.BenchmarkRoutes(100)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = NewDynamicRouteEngine(routes)
	}
}

func BenchmarkDynamicRouteEngineReload(b *testing.B) {
	routes := experimentroutes.BenchmarkRoutes(100)
	engine := NewDynamicRouteEngine(routes)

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
	engine := NewDynamicRouteEngine(routes)
	config := experimentworkload.ConfigFromEnv()
	if config.EventLog == "" && os.Getenv("ROUTE_WORKLOAD_EVENT_LOG") != "off" {
		config.EventLog = "gin-dynamic-route-events.jsonl"
	}
	report := experimentworkload.Run(engine, reloadBody, config)
	t.Log("\n" + report.String())
}

func BenchmarkDynamicRouteEngineHandle(b *testing.B) {
	engine := NewDynamicRouteEngine(experimentroutes.BenchmarkRoutes(100))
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

package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	experimentroutes "go.rtnl.ai/endeavor/dev/experiments/routes"
)

// BenchmarkRequestReloadMix measures handler work with a direct route reload
// after every Nth request. Reload work remains inside the benchmark timer.
func BenchmarkRequestReloadMix(b *testing.B) {
	routes := experimentroutes.BenchmarkRoutes(100)

	for _, reloadEvery := range []int{16, 32, 64, 128, 1024, 1 << 20} {
		reloadEvery := reloadEvery
		b.Run(fmt.Sprintf("reload-every-%d", reloadEvery), func(b *testing.B) {
			engine := NewDynamicRouteEngine(routes)
			request := httptest.NewRequest(http.MethodGet, "/route-99", nil)

			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				recorder := httptest.NewRecorder()
				engine.ServeHTTP(recorder, request)
				if recorder.Code != http.StatusOK {
					b.Fatal(recorder.Code)
				}
				if (i+1)%reloadEvery == 0 {
					engine.Reload(routes)
				}
			}
		})
	}
}

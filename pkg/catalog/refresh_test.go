package catalog_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/catalog"
	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal/fields"
)

func TestShouldQueueProviderSync(t *testing.T) {
	t.Parallel()

	stale := time.Now().Add(-2 * time.Hour)
	fresh := time.Now().Add(-10 * time.Minute)

	tests := []struct {
		name     string
		provider *models.Provider
		interval time.Duration
		startup  bool
		want     bool
	}{
		{
			name:     "startup queues non-disabled",
			provider: &models.Provider{Status: types.StatusError},
			interval: time.Hour,
			startup:  true,
			want:     true,
		},
		{
			name:     "disabled never queues",
			provider: &models.Provider{Status: types.StatusDisabled},
			interval: time.Hour,
			startup:  true,
			want:     false,
		},
		{
			name: "stale catalog queues",
			provider: &models.Provider{
				Status:        types.StatusConnected,
				CatalogCached: fields.Time(stale),
			},
			interval: time.Hour,
			startup:  false,
			want:     true,
		},
		{
			name: "fresh catalog skips",
			provider: &models.Provider{
				Status:        types.StatusConnected,
				CatalogCached: fields.Time(fresh),
			},
			interval: time.Hour,
			startup:  false,
			want:     false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := catalog.ShouldQueueProviderSyncForTest(tc.provider, tc.interval, tc.startup)
			require.Equal(t, tc.want, got)
		})
	}
}

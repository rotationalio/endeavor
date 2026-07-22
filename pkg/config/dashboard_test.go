package config_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config"
)

func TestGlobalUsageMetricsID(t *testing.T) {
	notAfter := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	idDate := config.GlobalUsageMetricsID.Timestamp()
	require.True(t, idDate.Before(notAfter), "global usage metrics ID cannot be after 2000-01-01")
}

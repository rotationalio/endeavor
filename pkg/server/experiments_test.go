package server_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/server"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/store/suite"
)

// TestExperimentSchedulingTransition verifies only the initial Draft-to-Ready
// transition schedules experiment work; later edits cannot enqueue duplicate runs.
func TestExperimentSchedulingTransition(t *testing.T) {
	tests := []struct {
		name     string
		previous enum.ExperimentStatus
		current  enum.ExperimentStatus
		expected bool
	}{
		{
			name:     "draft becomes ready",
			previous: enum.ExperimentStatusDraft,
			current:  enum.ExperimentStatusReady,
			expected: true,
		},
		{
			name:     "already ready",
			previous: enum.ExperimentStatusReady,
			current:  enum.ExperimentStatusReady,
			expected: false,
		},
		{
			name:     "draft remains draft",
			previous: enum.ExperimentStatusDraft,
			current:  enum.ExperimentStatusDraft,
			expected: false,
		},
		{
			name:     "active edit",
			previous: enum.ExperimentStatusActive,
			current:  enum.ExperimentStatusActive,
			expected: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			actual := server.ShouldScheduleExperimentForTest(test.previous, test.current)
			require.Equal(t, test.expected, actual)
		})
	}
}

// Ensures that UpdateExperimentCapabilities updates the experiment's
// capabilities alone.
func (s *ServerTestSuite) TestUpdateExperimentCapabilities() {
	t := s.T()
	ctx := s.Context()

	before, err := s.DBStore.RetrieveExperiment(ctx, suite.ExperimentID)
	require.NoError(t, err)

	expected := *before
	expected.Capabilities = &models.ExperimentCapabilities{
		{Type: resource.IntegrationPrompt, ID: suite.MCPPromptID},
		{Type: resource.IntegrationResource, ID: suite.MCPResourceID},
		{Type: resource.IntegrationTool, ID: suite.MCPToolID},
	}

	caps := api.ExperimentCapabilities{
		{Type: resource.IntegrationPrompt, ID: suite.MCPPromptID},
		{Type: resource.IntegrationResource, ID: suite.MCPResourceID},
		{Type: resource.IntegrationTool, ID: suite.MCPToolID},
	}
	body, err := json.Marshal(caps)
	require.NoError(t, err)

	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(
		http.MethodPut,
		"/experiments/"+suite.ExperimentID.String()+"/capabilities",
		bytes.NewReader(body),
	)
	c.Request.Header.Set("Content-Type", "application/json")
	c.Params = gin.Params{{Key: "id", Value: suite.ExperimentID.String()}}

	// Timestamps are persisted at millisecond precision; sleep so the updated
	// timestamp is after the original.
	time.Sleep(2 * time.Millisecond)
	require.Nil(t, s.Srv.UpdateExperimentCapabilities(ctx, c))

	after, err := s.DBStore.RetrieveExperiment(ctx, suite.ExperimentID)
	require.NoError(t, err)
	// Ensure the timestamp was changed, then update it so the full comparison works.
	require.True(t, after.Modified.Time().After(before.Modified.Time()))
	expected.Modified = after.Modified
	require.Equal(t, expected, *after)

}

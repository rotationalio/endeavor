package scene_test

import (
	"errors"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/web"
	"go.rtnl.ai/endeavor/pkg/web/scene"
)

// Guards against error pages losing shared scene fields during template rendering.
func TestErrorScenePreservesTemplateValues(t *testing.T) {
	t.Cleanup(config.Reset)
	require.NoError(t, config.Set(conftest.Config()))

	const wantErr = "request failed"
	page := scene.New(nil).Error(errors.New(wantErr))

	require.Equal(t, wantErr, page["Error"])
	require.NotEmpty(t, page[scene.CSRFErrorHeader])
	require.NotEmpty(t, page[scene.QuarterdeckCSRFErrorHeader])

	page = scene.New(nil).Error(nil)
	require.Empty(t, page["Error"])
	require.NotEmpty(t, page[scene.CSRFErrorHeader])

	render, err := web.NewRender(web.Templates())
	require.NoError(t, err)
	recorder := httptest.NewRecorder()
	require.NoError(t, render.Instance("errors/status/500.html", page).Render(recorder))
	require.Contains(t, recorder.Body.String(), "Something went very wrong")
	require.Contains(t, recorder.Body.String(), "Return to Endeavor")
}

package render_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/horizon/render"
	"go.rtnl.ai/endeavor/pkg/horizon/render/mock"
)

func TestRenderFunc(t *testing.T) {
	t.Run("NoError", func(t *testing.T) {
		renderer := render.RenderFunc(func(template string, data map[string]any) (string, error) {
			return "test", nil
		})

		out, err := render.Render(renderer, "", nil)
		require.NoError(t, err)
		require.Equal(t, "test", out)
	})

	t.Run("Error", func(t *testing.T) {
		terr := errors.New("test")
		renderer := render.RenderFunc(func(template string, data map[string]any) (string, error) {
			return "", terr
		})

		_, err := render.Render(renderer, "", nil)
		require.ErrorIs(t, err, terr)
	})
}

func TestValidateFunc(t *testing.T) {
	mockRenderer := &mock.Renderer{}
	t.Run("NoError", func(t *testing.T) {
		t.Cleanup(mockRenderer.Reset)
		validator := render.ValidateFunc(func(template string, data map[string]any) error {
			return nil
		})

		r := render.Make(mockRenderer, validator)
		_, err := render.Render(r, "", nil)
		require.NoError(t, err)
	})

	t.Run("Error", func(t *testing.T) {
		t.Cleanup(mockRenderer.Reset)

		terr := errors.New("test")
		validator := render.ValidateFunc(func(template string, data map[string]any) error {
			return terr
		})

		r := render.Make(mockRenderer, validator)
		_, err := render.Render(r, "", nil)
		require.ErrorIs(t, err, terr)
	})
}

func TestMake(t *testing.T) {
	t.Run("NoValidators", func(t *testing.T) {
		mock := &mock.Renderer{}
		renderer := render.Make(mock)

		for i := 0; i < 4; i++ {
			_, err := render.Render(renderer, "", nil)
			require.NoError(t, err)
			require.True(t, mock.Called(i+1))
		}
	})

	t.Run("Validator", func(t *testing.T) {
		mockRender := &mock.Renderer{}
		mockValidator := &mock.Validator{}
		renderer := render.Make(mockRender, mockValidator)

		for i := 0; i < 4; i++ {
			_, err := render.Render(renderer, "", nil)
			require.NoError(t, err)
			require.True(t, mockRender.Called(i+1))
			require.True(t, mockValidator.Called(i+1))
		}
	})

	t.Run("Validators", func(t *testing.T) {
		mockRender := &mock.Renderer{}
		mockValidators := []*mock.Validator{{}, {}, {}}
		renderer := render.Make(mockRender, mockValidators[0], mockValidators[1], mockValidators[2])

		for i := 0; i < 4; i++ {
			_, err := render.Render(renderer, "", nil)
			require.NoError(t, err)
			require.True(t, mockRender.Called(i+1))

			for _, validator := range mockValidators {
				require.True(t, validator.Called(i+1))
			}
		}
	})

	t.Run("ValidatorError", func(t *testing.T) {
		// The validator that creates the error should stop the rendering process.
		mockRenderer := &mock.Renderer{}
		first := &mock.Validator{}
		erroring := mock.ValidateErr(errors.New("test"))
		final := &mock.Validator{}

		renderer := render.Make(mockRenderer, first, erroring, final)

		_, err := render.Render(renderer, "", nil)
		require.ErrorIs(t, err, erroring.Err)
		require.True(t, first.Called(1))
		require.True(t, erroring.Called(1))
		require.True(t, final.Called(0))
		require.True(t, mockRenderer.Called(0))
	})

	t.Run("NoValidateOnRender", func(t *testing.T) {
		// To prevent duplicate validation, the Render() method of the generic renderer
		// should not call the Validate() method of the validators.
		mockRenderer := &mock.Renderer{}
		mockValidator := &mock.Validator{}
		renderer := render.Make(mockRenderer, mockValidator)

		// NOTE: a direct call to the Render() method of the generic renderer should not
		// call the Validate() method of the validators, like render.Render does.
		_, err := renderer.Render("", nil)
		require.NoError(t, err)
		require.True(t, mockRenderer.Called(1))
		require.True(t, mockValidator.Called(0))
	})

	t.Run("NilPanic", func(t *testing.T) {
		renderer := render.Make(nil)
		require.Panics(t, func() {
			renderer.Render("", nil)
		})
	})
}

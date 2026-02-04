package docs_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/docs"
	"go.rtnl.ai/endeavor/pkg/web"
	"go.rtnl.ai/gimlet/logger"
)

func init() {
	// Required environment variables should be set
	os.Setenv("ENDEAVOR_STATIC_ROOT", filepath.Join(os.Getenv("GOPATH"), "src", "go.rtnl.ai", "endeavor", "pkg", "web", "static"))
}

func TestRoutes(t *testing.T) {
	// Discard logging
	logger.Discard()
	defer logger.ResetLogger()

	// Setup a gin router and httptest server
	gin.SetMode("test")
	router := gin.Default()

	// Setup HTML template renderer.
	var err error
	router.HTMLRender, err = web.NewRender(web.Templates())
	require.NoError(t, err, "could not create HTML renderer")

	// Add documentation routes
	docs.Routes(router.Group("/docs"))

	srv := httptest.NewServer(router)
	defer srv.Close()

	for _, page := range docs.Docs() {
		t.Run(page.Title, func(t *testing.T) {
			rep, err := srv.Client().Get(srv.URL + page.Href)
			require.NoError(t, err, "could not fetch page or render template")
			require.Equal(t, http.StatusOK, rep.StatusCode, "expected a Ok response with the rendered template")

			// Test all subpages
			for _, subpage := range page.Pages {
				t.Run(subpage.Title, func(t *testing.T) {
					rep, err := srv.Client().Get(srv.URL + subpage.Href())
					require.NoError(t, err, "could not fetch subpage or render template")
					require.Equal(t, http.StatusOK, rep.StatusCode, "expected a Ok response with the rendered template")
				})
			}
		})
	}
}

func TestNavigation(t *testing.T) {
	docsPage := &docs.DocsPage{Title: "Page 1", Href: "/page-one"}
	subpage1 := docs.NewSubPage("Subpage 1", "/subpage-one", docsPage)
	subpage2 := docs.NewSubPage("Subpage 2", "/subpage-two", docsPage)
	subpage3 := docs.NewSubPage("Subpage 3", "/subpage-three", docsPage)

	tests := []struct {
		name     string
		current  any
		wantPrev any
		wantNext any
	}{
		{
			name:     "Page 1 - No Previous Page",
			current:  docsPage,
			wantPrev: nil,
			wantNext: subpage1,
		},
		{
			name:     "SubPage 1 - Prev is Page 1, Next is SubPage 2",
			current:  subpage1,
			wantPrev: docsPage,
			wantNext: subpage2,
		},
		{
			name:     "SubPage 2 - Prev is SubPage 1, Next is SubPage 3",
			current:  subpage2,
			wantPrev: subpage1,
			wantNext: subpage3,
		},
		{
			name:     "SubPage 3 (Last) - Prev is SubPage 2, No Next Page",
			current:  subpage3,
			wantPrev: subpage2,
			wantNext: nil,
		},
	}

	for i, tc := range tests {
		t.Run(fmt.Sprintf("Test Case %d", i), func(t *testing.T) {
			// Check the Previous page link.
			if prevPage, ok := tc.current.(interface{ Previous() any }); ok {
				if prevPage.Previous() != tc.wantPrev {
					t.Errorf("Previous page link does not match. Got %v, want %v", prevPage.Previous(), tc.wantPrev)
				}
			}

			// Check the Next page link.
			if nextPage, ok := tc.current.(interface{ Next() any }); ok {
				if nextPage.Next() != tc.wantNext {
					t.Errorf("Next page link does not match. Got %v, want %v", nextPage.Next(), tc.wantNext)
				}
			}
		})
	}
}

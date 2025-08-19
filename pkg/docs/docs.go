package docs

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/web/scene"
)

type Documentation []*DocsPage

type DocsPage struct {
	Title    string
	Template string
	Href     string
	Icon     string
	Pages    []*SubPage
}

type SubPage struct {
	Title    string
	Template string
	Rel      string
	parent   *DocsPage
}

// Add all new documentation pages here.
var docs = Documentation{
	{
		Title:    "Introduction",
		Template: "docs/introduction/index.html",
		Href:     "",
		Icon:     "atlas",
		Pages: []*SubPage{
			{
				Title:    "Getting Started",
				Template: "docs/introduction/getting-started.html",
				Rel:      "getting-started",
			},
			{
				Title:    "Using Endeavor",
				Template: "docs/introduction/using-endeavor.html",
				Rel:      "using-endeavor",
			},
			{
				Title:    "Walkthrough",
				Template: "docs/introduction/walkthrough.html",
				Rel:      "walkthrough",
			},
		},
	},
	{
		Title:    "Effective Experimentation",
		Template: "docs/experiments/index.html",
		Href:     "experiments",
		Icon:     "flask",
	},
	{
		Title:    "Frequently Asked Questions",
		Template: "docs/faq/index.html",
		Href:     "faq",
		Icon:     "question-circle",
		Pages: []*SubPage{
			{
				Title:    "Glossary",
				Template: "docs/faq/glossary.html",
				Rel:      "glossary",
			},
		},
	},
}

func Routes(g *gin.RouterGroup) {
	basePath := g.BasePath()
	if !strings.HasSuffix(basePath, "/") {
		basePath += "/"
	}

	for _, page := range docs {
		// Add Top Level Page
		g.GET(page.Href, page.Handler)

		// Add any sub-pages
		for _, subPage := range page.Pages {
			subPage.parent = page
			g.GET(subPage.Href(), subPage.Handler())
		}

		// Update the href with the base path for template handling.
		if strings.HasPrefix(page.Href, "/") {
			page.Href = strings.TrimPrefix(page.Href, "/")
		}
		page.Href = basePath + page.Href
	}
}

func (d *DocsPage) Handler(c *gin.Context) {
	ctx := scene.New(c)
	ctx["Docs"] = docs
	ctx["Page"] = d
	c.HTML(http.StatusOK, d.Template, ctx)
}

func (d *SubPage) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := scene.New(c)
		ctx["Docs"] = docs
		ctx["Parent"] = d.parent
		ctx["Page"] = d
		c.HTML(http.StatusOK, d.Template, ctx)
	}
}

func (d *SubPage) Href() string {
	if strings.HasPrefix(d.Rel, "/") {
		d.Rel = strings.TrimPrefix(d.Rel, "/")
	}

	if strings.HasSuffix(d.parent.Href, "/") {
		return d.parent.Href + d.Rel
	}
	return d.parent.Href + "/" + d.Rel
}

func (d *DocsPage) Active(p any) bool {
	switch p := p.(type) {
	case *DocsPage:
		return d == p
	case *SubPage:
		return d == p.parent
	}
	return false
}

func (d *SubPage) Active(p any) bool {
	switch p := p.(type) {
	case *DocsPage:
		return d.parent == p
	case *SubPage:
		return d == p
	}
	return false
}

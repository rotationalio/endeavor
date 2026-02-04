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
	HideNav  bool
	Pages    []*SubPage
}

type SubPage struct {
	Title    string
	Template string
	Rel      string
	parent   *DocsPage
	href     string
}

// Add all new documentation pages here.
var docs = Documentation{
	{
		Title:    "Introduction",
		Template: "docs/introduction/index.html",
		Href:     "",
		Icon:     "atlas",
		HideNav:  true,
		Pages: []*SubPage{
			{
				Title:    "Getting Started",
				Template: "docs/introduction/getting-started.html",
				Rel:      "getting-started",
			},
			{
				Title:    "Compass (AI Assistant)",
				Template: "docs/introduction/compass.html",
				Rel:      "compass",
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
		Title:    "Agents",
		Template: "docs/agents/index.html",
		Href:     "agents",
		Icon:     "robot",
		HideNav:  false,
		Pages: []*SubPage{
			{
				Title:    "Managing Agents",
				Template: "docs/agents/managing-agents.html",
				Rel:      "managing-agents",
			},
			{
				Title:    "Business-Aligned Objective",
				Template: "docs/agents/bao.html",
				Rel:      "add-bao",
			},
		},
	},
	{
		Title:    "Tasks",
		Template: "docs/tasks/index.html",
		Href:     "tasks",
		Icon:     "space-shuttle",
		HideNav:  false,
		Pages: []*SubPage{
			{
				Title:    "Managing Tasks",
				Template: "docs/tasks/managing-tasks.html",
				Rel:      "managing-tasks",
			},
		},
	},
	{
		Title:    "Test Cases",
		Template: "docs/test_cases/index.html",
		Href:     "test-cases",
		Icon:     "vials",
		Pages: []*SubPage{
			{
				Title:    "Managing Test Cases",
				Template: "docs/test_cases/manage-test-cases.html",
				Rel:      "manage-test-cases",
			},
		},
	},
	{
		Title:    "Metrics",
		Template: "docs/metrics/index.html",
		Href:     "metrics",
		Icon:     "calculator",
		HideNav:  false,
		Pages: []*SubPage{
			{
				Title:    "User Feedback Metrics",
				Template: "docs/metrics/user-feedback.html",
				Rel:      "user-feedback",
			},
			{
				Title:    "Automated Metrics",
				Template: "docs/metrics/automated-metrics.html",
				Rel:      "automated",
			},
		},
	},
	{
		Title:    "Effective Experimentation",
		Template: "docs/experiments/index.html",
		Href:     "experiments",
		Icon:     "flask",
		HideNav:  false,
		Pages: []*SubPage{
			{
				Title:    "Managing Experiments",
				Template: "docs/experiments/manage-experiments.html",
				Rel:      "manage-experiments",
			},
			{
				Title:    "Viewing Experiments",
				Template: "docs/experiments/view-experiment.html",
				Rel:      "view-experiment",
			},
			{
				Title:    "Reviewing Generations",
				Template: "docs/experiments/review-generations.html",
				Rel:      "review-generations",
			},
		},
	},
	{
		Title:    "LLM Registry",
		Template: "docs/registry/index.html",
		Href:     "registry",
		Icon:     "brain",
		HideNav:  false,
		Pages: []*SubPage{
			{
				Title:    "Manage LLM Registry",
				Template: "docs/registry/manage-llms.html",
				Rel:      "manage-llms",
			},
		},
	},
	{
		Title:    "Model Context Protocol (MCP)",
		Template: "docs/mcp/index.html",
		Href:     "mcp",
		Icon:     "wrench",
		HideNav:  false,
		Pages: []*SubPage{
			{
				Title:    "Managing MCP Servers",
				Template: "docs/mcp/manage-mcp.html",
				Rel:      "manage-mcp",
			},
			{
				Title:    "Enabling Tools",
				Template: "docs/mcp/experiment_tools.html",
				Rel:      "enable-tools",
			},
		},
	},
	{
		Title:    "Frequently Asked Questions",
		Template: "docs/faq/index.html",
		Href:     "faq",
		Icon:     "question-circle",
		HideNav:  false,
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
		// Ensure the page href has no / prefix or suffix
		page.Href = strings.Trim(page.Href, "/")

		// Add Top Level Page
		g.GET(page.Href, page.Handler)

		// Add any sub-pages
		for _, subPage := range page.Pages {
			// Ensure the subpage href has no / prefix or suffix
			subPage.Rel = strings.Trim(subPage.Rel, "/")
			subPage.parent = page

			// Create the subpage route
			g.GET(subPage.Href(), subPage.Handler())

			// Update the internal href with the base path for sidebar processing.
			if page.Href != "" {
				subPage.href = basePath + page.Href + "/" + subPage.Rel
			} else {
				subPage.href = basePath + subPage.Rel
			}
		}

		// Update the href with the base path for template handling.
		page.Href = basePath + page.Href
	}
}

func (d *DocsPage) Handler(c *gin.Context) {
	ctx := scene.New(c)
	ctx["Docs"] = docs
	ctx["Page"] = d
	ctx["HideNav"] = d.HideNav
	c.HTML(http.StatusOK, d.Template, ctx)
}

func (d *SubPage) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := scene.New(c)
		ctx["Docs"] = docs
		ctx["Parent"] = d.parent
		ctx["Page"] = d
		ctx["HideNav"] = d.parent.HideNav
		c.HTML(http.StatusOK, d.Template, ctx)
	}
}

func (d *SubPage) Href() string {
	if d.href == "" {
		return d.parent.Href + "/" + d.Rel
	}
	return d.href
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

// Set previous for first docs page to nil because it is the first in the section.
func (d *DocsPage) Previous() any {
	return nil
}

// The next page is the first subpage of the docs page.
func (d *DocsPage) Next() any {
	if d == nil || len(d.Pages) == 0 {
		return nil
	}
	return d.Pages[0]
}

// Get the previous subpage if one exists.
func (d *SubPage) Previous() any {
	i := d.findIndex()
	switch {
	case i < 0:
		return nil
	case i == 0:
		return d.parent
	default:
		return d.parent.Pages[i-1]
	}
}

// Get the next subpage if one exists.
func (d *SubPage) Next() any {
	i := d.findIndex()
	if i < 0 || i >= len(d.parent.Pages)-1 {
		return nil
	}
	return d.parent.Pages[i+1]
}

// Find subpage within the parent page list.
func (d *SubPage) findIndex() int {
	for i, p := range d.parent.Pages {
		if p == d {
			return i
		}
	}
	return -1
}

// Return documentation for testing.
func Docs() Documentation {
	return docs
}

// Create a subpage for testing.
func NewSubPage(title, href string, parent *DocsPage) *SubPage {
	subpage := &SubPage{
		Title:  title,
		href:   href,
		parent: parent,
	}

	parent.Pages = append(parent.Pages, subpage)

	return subpage
}

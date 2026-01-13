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
	href     string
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
		Title:    "Tasks",
		Template: "docs/tasks/index.html",
		Href:     "tasks",
		Icon:     "space-shuttle",
		Pages: []*SubPage{
			{
				Title:    "Managing Tasks",
				Template: "docs/tasks/managing-tasks.html",
				Rel:      "managing-tasks",
			},
		},
	},
	{
		Title:    "Agents",
		Template: "docs/agents/index.html",
		Href:     "agents",
		Icon:     "robot",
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
			{
				Title:    "Tasks",
				Template: "docs/agents/tasks.html",
				Rel:      "tasks",
			},
		},
	},
	{
		Title:    "Effective Experimentation",
		Template: "docs/experiments/index.html",
		Href:     "experiments",
		Icon:     "flask",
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
		Title:    "LLM Registry",
		Template: "docs/registry/index.html",
		Href:     "registry",
		Icon:     "brain",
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
		Icon:     "circle-nodes",
		Pages: []*SubPage{
			{
				Title:    "Adding an Existing Server Integration",
				Template: "docs/mcp/add_existing_integration.html",
				Rel:      "existing-integration",
			},
			{
				Title:    "Enabling Tools for an Experiment",
				Template: "docs/mcp/experiment_tools.html",
				Rel:      "experiment-tools",
			},
			{
				Title:    "Deleting an Integration",
				Template: "docs/mcp/delete_integration.html",
				Rel:      "adding-remote-servers",
			},
		},
	},
	{
		Title:    "Automated Metrics",
		Template: "docs/metrics/automated/index.html",
		Href:     "automated-metrics",
		Icon:     "square-root-variable",
	},
	{
		Title:    "User Feedback Metrics",
		Template: "docs/metrics/user_feedback/index.html",
		Href:     "user-feedback-metrics",
		Icon:     "calculator",
		Pages: []*SubPage{
			{
				Title:    "Adding User Feedback Metrics",
				Template: "docs/metrics/user_feedback/adding_metrics.html",
				Rel:      "adding-metrics",
			},
			{
				Title:    "Submitting Scores for User Feedback Metrics",
				Template: "docs/metrics/user_feedback/submitting_scores.html",
				Rel:      "submitting-scores",
			},
		},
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

// Return documentation for testing.
func Docs() Documentation {
	return docs
}

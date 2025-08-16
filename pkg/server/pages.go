package server

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/ulid"
)

func (s *Server) Homepage(c *gin.Context) {
	c.HTML(http.StatusOK, "pages/home/index.html", scene.New(c))
}

func (s *Server) AgentsPage(c *gin.Context) {
	c.HTML(http.StatusOK, "pages/agents/index.html", scene.New(c))
}

func (s *Server) AgentsDetailPage(c *gin.Context) {
	var (
		err     error
		agentID ulid.ULID
	)

	if agentID, err = ulid.Parse(c.Param("id")); err != nil {
		return
	}

	ctx := scene.New(c)
	ctx["ID"] = agentID
	c.HTML(http.StatusOK, "pages/agents/detail.html", ctx)
}

func (s *Server) ExperimentsPage(c *gin.Context) {
	c.HTML(http.StatusOK, "pages/experiments/index.html", scene.New(c))
}

func (s *Server) ExperimentsCreate(c *gin.Context) {
	ctx := scene.New(c)
	c.HTML(http.StatusOK, "pages/experiments/create.html", ctx)
}

func (s *Server) ExperimentsDetailPage(c *gin.Context) {
	var (
		err          error
		experimentID ulid.ULID
	)

	// Parse the experiment ID from the URL.
	if experimentID, err = ulid.Parse(c.Param("id")); err != nil {
		return
	}

	// Generate the scene and pass the experiment ID.
	ctx := scene.New(c)
	ctx["ID"] = experimentID

	c.HTML(http.StatusOK, "pages/experiments/detail.html", ctx)
}

func (s *Server) TasksDetailPage(c *gin.Context) {
	var (
		err    error
		taskID ulid.ULID
	)

	if taskID, err = ulid.Parse(c.Param("id")); err != nil {
		return
	}

	ctx := scene.New(c)
	ctx["ID"] = taskID
	c.HTML(http.StatusOK, "pages/tasks/detail.html", ctx)
}

func (s *Server) RunsResultsPage(c *gin.Context) {
	var (
		err   error
		runID ulid.ULID
	)

	if runID, err = ulid.Parse(c.Param("id")); err != nil {
		return
	}

	ctx := scene.New(c)
	ctx["ID"] = runID
	c.HTML(http.StatusOK, "pages/runs/results.html", ctx)
}

func (s *Server) TasksPage(c *gin.Context) {
	c.HTML(http.StatusOK, "pages/tasks/index.html", scene.New(c))
}

func (s *Server) TaskCreatePage(c *gin.Context) {
	var (
		err     error
		agentID ulid.ULID
	)

	if agentID, err = ulid.Parse(c.Param("id")); err != nil {
		return
	}

	url := fmt.Sprintf("/v1/agents/%s/tasks", agentID)

	ctx := scene.New(c)
	ctx["ID"] = agentID
	ctx["TasksURL"] = url

	c.HTML(http.StatusOK, "pages/tasks/create.html", ctx)
}

func (s *Server) LoginPage(c *gin.Context) {
	c.HTML(http.StatusOK, "auth/login.html", scene.New(c))
}

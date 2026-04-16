package server

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/compass/v1"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
)

func (s *Server) GenerateDomain(c *gin.Context) {
	var (
		in  *compass.GenerateDomainRequest
		err error
	)

	_, _, spanEnd := newSpan(c, "api.getDomain")
	defer func() { spanEnd("got domain", err) }()

	in = &compass.GenerateDomainRequest{}
	if err = c.BindJSON(in); err != nil {
		fmt.Println("error binding json", err)
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse generate domain request"))
		return
	}

	if in.Document == "" {
		c.JSON(http.StatusBadRequest, api.Error("document is required"))
		return
	}

	out, err := s.compass.GenerateDomain(c, in)
	if err != nil {
		fmt.Println("error generating domain", err)
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not generate domain"))
		return
	}

	if !htmx.IsHTMXRequest(c) {
		fmt.Println("not an htmx request")
		err = ErrHTMXOnly
		c.JSON(http.StatusNotAcceptable, api.Error(ErrHTMXOnly))
		return
	}

	data := scene.New(c).WithAPIData(out)

	c.HTML(http.StatusOK, "workspace/compass/partials/domain.html", data)
}

func (s *Server) GenerateAgentPreview(c *gin.Context) {
	var (
		in  *compass.GenerateAgentPreviewRequest
		err error
	)
	_, _, spanEnd := newSpan(c, "api.defineBusinessObjective")
	defer func() { spanEnd("defined business objective", err) }()

	in = &compass.GenerateAgentPreviewRequest{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse preview agent request"))
		return
	}

	// TODO: Move to a validate method.
	if in.Document == "" {
		c.JSON(http.StatusBadRequest, api.Error("document is required"))
		return
	}

	if in.Domain == "" {
		c.JSON(http.StatusBadRequest, api.Error("domain is required"))
		return
	}

	if in.Name == "" {
		c.JSON(http.StatusBadRequest, api.Error("name is required"))
		return
	}

	if in.Description == "" {
		c.JSON(http.StatusBadRequest, api.Error("description is required"))
		return
	}

	out, err := s.compass.GenerateAgentPreview(c, in)
	if err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not define business objective"))
		return
	}

	// Set the name and description in the response.
	if out != nil {
		out.Name = in.Name
		out.Description = in.Description
	}

	if !htmx.IsHTMXRequest(c) {
		err = ErrHTMXOnly
		c.JSON(http.StatusNotAcceptable, api.Error(ErrHTMXOnly))
		return
	}

	data := scene.New(c).WithAPIData(out)

	c.HTML(http.StatusOK, "workspace/compass/partials/preview_agent.html", data)
}

func (s *Server) GenerateTasksAndMetrics(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, api.Error("not implemented"))
}

func (s *Server) GenerateTestCases(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, api.Error("not implemented"))
}

func (s *Server) GenerateExperimentation(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, api.Error("not implemented"))
}

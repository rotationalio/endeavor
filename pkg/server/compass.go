package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/compass/v1"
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
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not generate domain"))
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "workspace/compass/partials/domain.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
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

	/* 	if in.Name == "" {
	   		c.JSON(http.StatusBadRequest, api.Error("name is required"))
	   		return
	   	}

	   	if in.Description == "" {
	   		c.JSON(http.StatusBadRequest, api.Error("description is required"))
	   		return
	   	} */

	out, err := s.compass.GenerateAgentPreview(c, in)
	if err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not define business objective"))
		return
	}

	// Set the name and description in the response.
	out.Name = in.Name
	out.Description = in.Description

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "workspace/compass/partials/preview_agent.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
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

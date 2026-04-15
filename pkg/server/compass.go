package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/compass/v1"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
)

func (s *Server) GetDomain(c *gin.Context) {
	var (
		in  *compass.DomainExtractionRequest
		err error
	)

	_, _, spanEnd := newSpan(c, "api.getDomain")
	defer func() { spanEnd("got domain", err) }()

	in = &compass.DomainExtractionRequest{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse domain extraction request"))
		return
	}

	if in.Document == "" {
		c.JSON(http.StatusBadRequest, api.Error("document is required"))
		return
	}

	out, err := s.compass.DomainExtraction(c, in)
	if err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not get domain"))
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "workspace/compass/partials/domain.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})

	// Trigger the domain created event to initiate a request
	// to define the business objective.
	if htmx.TriggerCreateEvent(c, htmx.HTMXDomain) {
		return
	}
}

func (s *Server) DefineBusinessObjective(c *gin.Context) {
	var (
		in  *compass.PreviewAgentRequest
		err error
	)
	_, _, spanEnd := newSpan(c, "api.defineBusinessObjective")
	defer func() { spanEnd("defined business objective", err) }()

	in = &compass.PreviewAgentRequest{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse preview agent request"))
		return
	}

	if in.Document == "" {
		c.JSON(http.StatusBadRequest, api.Error("document is required"))
		return
	}

	if in.Domain == "" {
		c.JSON(http.StatusBadRequest, api.Error("domain is required"))
		return
	}

	out, err := s.compass.PreviewAgent(c, in)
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

func (s *Server) CreateTasksAndMetrics(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, api.Error("not implemented"))
}

func (s *Server) TestCaseGeneration(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, api.Error("not implemented"))
}

func (s *Server) Experimentation(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, api.Error("not implemented"))
}

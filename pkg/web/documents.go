package web

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	dberr "github.com/rotationalio/endeavor/pkg/store/errors"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"github.com/rotationalio/endeavor/pkg/web/api/v1"
	"github.com/rotationalio/endeavor/pkg/web/scene"
	"go.rtnl.ai/ulid"
)

func (s *Server) ListDocuments(c *gin.Context) {
	var (
		err  error
		in   *api.DocumentListQuery
		out  *api.DocumentList
		docs []*models.Document
	)

	// Parse the URL parameters from the input request
	in = &api.DocumentListQuery{}
	if err = c.BindQuery(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse documents list query"))
		return
	}

	// Fetch the list of documents from the store
	if docs, err = s.documents.ListDocuments(c.Request.Context()); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list documents"))
		return
	}

	if out, err = api.NewDocumentList(docs); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process documents list request"))
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "partials/documents/list.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) GetDocument(c *gin.Context) {
	var (
		err      error
		id       ulid.ULID
		document *models.Document
		out      *api.Document
	)

	// Parse the document ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("document not found"))
		return
	}

	// Fetch the document from the store
	if document, err = s.documents.GetDocument(c.Request.Context(), id); err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("document not found"))
			return
		}

		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not get document"))
		return
	}

	if out, err = api.NewDocument(document); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process document request"))
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "partials/documents/detail.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

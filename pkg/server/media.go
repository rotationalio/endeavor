package server

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/images"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/gimlet/auth"
	"go.rtnl.ai/horizon/modality"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
	hmime "go.rtnl.ai/x/mime"
)

//=============================================================================
// Media Routes
//=============================================================================

const (
	mediaListTemplate      = "workspace/media/partials/list.html"
	mediaTestCasesTemplate = "studio/testcases/partials/media_list.html"
	mediaEditTemplate      = "workspace/media/forms/edit.html"
	mediaDeleteTemplate    = "components/modals/delete.html"
	mediaThumbnailTemplate = "workspace/media/partials/thumbnail.html"
)

// ListMedia returns a paginated list of media.
func (s *Server) ListMedia(htmlName string) HandlerFunc {
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		var (
			err         error
			in          *api.MediaListQuery
			media       []*models.Media
			out         *api.MediaList
			queryFilter *filter.Filter
		)

		// Parse URL parameters from the input request.
		in = &api.MediaListQuery{}
		if err = c.ShouldBindQuery(in); err != nil {
			return api.Error(http.StatusBadRequest, err, "could not parse media list query")
		}

		// Create a filter from the query parameters.
		queryFilter = in.Filter(DefaultListOrder)
		if in.ContentType != "" {
			queryFilter.And("content_type", filter.Eq, in.ContentType)
		}
		// Filter media by modality bitmask. Modalities are stored as bit flags, so
		// multiple values can be combined in one query (e.g. image|audio).
		// (modality & mask) != 0 matches rows that include any of the requested bits.
		if !in.Modality.IsZero() {
			queryFilter.And(fmt.Sprintf("modality %s %d", filter.BitAnd, in.Modality), filter.Ne, 0)
		}
		if !in.CreatedBy.IsZero() {
			queryFilter.And("created_by", filter.Eq, in.CreatedBy)
		}

		if media, err = s.store.ListMedia(ctx, queryFilter); err != nil {
			return s.ReplyStoreError(err, resource.Media)
		}

		out = api.NewMediaList(media, &in.PageQuery)
		data := scene.New(c).WithAPIData(out)

		// The test case edit form renders existing attachments separately from
		// the media available for selection. Keep this filtering specific to
		// that partial so the general media list remains unchanged.
		if htmlName == mediaTestCasesTemplate {
			selectedMedia := make(map[string]bool)
			if testcaseID, parseErr := ulid.Parse(c.Query("test_case_id")); parseErr == nil && !testcaseID.IsZero() {
				var version *models.TestCaseVersion
				if version, err = s.store.RetrieveLatestTestCaseVersion(ctx, testcaseID); err != nil {
					return s.ReplyStoreError(err, resource.TestCaseVersion)
				}
				for _, attachment := range version.Attachments {
					selectedMedia[attachment.ID.String()] = true
				}
			}
			data["SelectedMedia"] = selectedMedia
		}

		c.Negotiate(http.StatusOK, gin.Negotiate{
			Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
			Data:     out,
			HTMLName: htmlName,
			HTMLData: data,
		})
		return nil
	}
}

// CreateMedia creates a new media object for a user.
func (s *Server) CreateMedia(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err         error
		in          *api.Media
		media       *models.Media
		claims      *auth.Claims
		subjectType auth.SubjectType
		subjectID   ulid.ULID
	)

	in = &api.Media{}
	if err = c.ShouldBind(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse media data")
	}

	if err = in.Validate(c.Request.Method, ulid.Null); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "invalid media data")
	}

	if media, err = in.Model(); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not deserialize request into model")
	}

	if claims, err = auth.GetClaims(c); err != nil {
		return api.Error(http.StatusUnauthorized, err, "could not authenticate request")
	}

	if subjectType, subjectID, err = claims.SubjectID(); err != nil {
		return api.Error(http.StatusUnauthorized, err, "could not parse auth subject")
	}

	switch subjectType {
	case auth.SubjectUser:
		if media.CreatedBy, herr = s.resolveMediaCreatedBy(ctx, claims, subjectID); herr != nil {
			return herr
		}
	case auth.SubjectAPIKey:
		// TODO: enable APIKey media uploads; need to get userid from Quarterdeck?
		fallthrough
	default:
		return api.Error(http.StatusForbidden, errors.ErrWrongSubjectType, "unsupported auth subject for media creation")
	}

	if media, err = s.storeMultipartFile(ctx, in.File); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process media file")
	}

	media.Description = sql.NullString{String: in.Description, Valid: in.Description != ""}
	media.CreatedBy = ulid.NullULID{ULID: subjectID, Valid: true}

	if err = s.store.CreateMedia(ctx, media); err != nil {
		return s.ReplyStoreError(err, resource.Media)
	}

	if htmx.TriggerCreateEvent(c, resource.Media) {
		return nil
	}

	c.JSON(http.StatusCreated, api.NewMedia(media))
	return nil
}

// RetrieveMedia returns the metadata for a single media object by ID.
func (s *Server) RetrieveMedia(htmlName string, delete bool) HandlerFunc {
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		var (
			err        error
			id         ulid.ULID
			media      *models.Media
			out        *api.Media
			references []resource.Reference
		)

		if id, herr = ParseULID(c, "id"); herr != nil {
			return herr
		}

		if err = s.store.WithReadOnly(ctx, func(tx *store.Txn) error {
			if media, err = tx.RetrieveMedia(id); err != nil {
				return err
			}

			// Include test cases for delete modals
			if delete {
				query := filter.Where("media_id", filter.Eq, id)

				var cursor tidal.Cursor[*models.TestCaseAttachment]
				if cursor, err = tx.ListTestCaseAttachments(query); err != nil {
					return err
				}
				defer cursor.Close()

				for cursor.Next() {
					var attachment *models.TestCaseAttachment
					if attachment, err = cursor.Model(); err != nil {
						return err
					}

					references = append(references, resource.Reference{
						Resource: resource.TestCaseVersion,
						ID:       attachment.TestCaseVersionID,
					})
				}
			}

			return nil
		}); err != nil {
			return s.ReplyStoreError(err, resource.Media)
		}

		if media, err = s.store.RetrieveMedia(ctx, id); err != nil {
			return s.ReplyStoreError(err, resource.Media)
		}

		out = api.NewMedia(media)
		c.Negotiate(http.StatusOK, gin.Negotiate{
			Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
			Data:     out,
			HTMLName: htmlName,
			HTMLData: scene.New(c).WithResource(resource.Media, out.Name, out.URL(), references...).WithAPIData(out),
		})
		return nil
	}
}

// Streams thumbnail bytes for an image by ID.
func (s *Server) RetrieveMediaThumbnail(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	id, herr := ParseULID(c, "id")
	if herr != nil {
		return herr
	}

	media, err := s.store.RetrieveMedia(ctx, id)
	if err != nil {
		return s.ReplyStoreError(err, resource.Media)
	}

	if herr = s.ensureMediaThumbnail(ctx, media); herr != nil {
		return herr
	}

	thumbnail, err := s.blobs.Get(ctx, media.ThumbsURI.String)
	if err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not retrieve thumbnail")
	}
	defer thumbnail.Close()

	prefix := make([]byte, 512)
	n, err := io.ReadFull(thumbnail, prefix)
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		return api.Error(http.StatusInternalServerError, err, "could not read thumbnail")
	}

	contentType := http.DetectContentType(prefix[:n])
	reader := io.MultiReader(bytes.NewReader(prefix[:n]), thumbnail)
	c.DataFromReader(http.StatusOK, -1, contentType, reader, nil)
	return nil
}

// Renders the HTMX thumbnail partial for an image.
func (s *Server) RetrieveMediaThumbnailUI(htmlName string) HandlerFunc {
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		id, herr := ParseULID(c, "id")
		if herr != nil {
			return herr
		}

		media, err := s.store.RetrieveMedia(ctx, id)
		if err != nil {
			return s.ReplyStoreError(err, resource.Media)
		}

		if herr = s.ensureMediaThumbnail(ctx, media); herr != nil {
			return herr
		}

		alt := media.Name
		if media.Description.Valid {
			alt = media.Description.String
		}

		out := &api.MediaThumbnail{URL: "/v2/media/" + media.ID.String() + "/thumbnail", Alt: alt}
		c.HTML(http.StatusOK, htmlName, scene.New(c).WithAPIData(out))
		return nil
	}
}

// Ensures that the thumbnail for the given media is generated and stored in
// the blob store. Returns an error for non-image media or if the thumbnail
// could not be generated.
func (s *Server) ensureMediaThumbnail(ctx context.Context, media *models.Media) *errors.HTTPError {
	if !media.ContentType.IsImage() {
		return api.Error(http.StatusBadRequest, errors.ErrUnsupportedMediaType, "thumbnail is only available for image media")
	}

	if media.ThumbsURI.Valid {
		return nil
	}

	img, err := s.blobs.Get(ctx, media.URI)
	if err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not retrieve media file")
	}
	defer img.Close()

	data, err := images.Thumbnail(img, media.ContentType, s.conf.Images.Thumbnail.Width, s.conf.Images.Thumbnail.Height, s.conf.Images.Thumbnail.InterpolationFilter)
	if err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not generate thumbnail")
	}

	uri, err := s.blobs.Put(ctx, bytes.NewReader(data))
	if err != nil && !errors.Is(err, errors.ErrAlreadyExists) {
		return api.Error(http.StatusInternalServerError, err, "could not store thumbnail")
	}

	media.ThumbsURI = sql.NullString{String: uri, Valid: true}
	if err = s.store.UpdateMedia(ctx, media); err != nil {
		return s.ReplyStoreError(err, resource.Media)
	}
	return nil
}

// DownloadMedia retrieves a media file by ID and provides it as a download.
// The :filename path segment is cosmetic for browsers and is not validated here.
func (s *Server) DownloadMedia(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		id    ulid.ULID
		media *models.Media
		err   error
		f     io.ReadCloser
	)

	if id, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	if media, err = s.store.RetrieveMedia(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Media)
	}

	if f, err = s.blobs.Get(ctx, media.URI); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not find media file object")
	}
	defer f.Close()

	c.Header("Content-Type", media.ContentType.String())
	c.Header("Content-Length", strconv.FormatInt(media.FileSize, 10))
	if disp := contentDispositionAttachment(media.Name); disp != "" {
		c.Header("Content-Disposition", disp)
	}
	c.Status(http.StatusOK)
	io.Copy(c.Writer, f)
	return nil
}

// UpdateMedia updates an existing media object.
func (s *Server) UpdateMedia(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err error
		id  ulid.ULID
		in  *api.Media
		out *models.Media
	)

	if id, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	in = &api.Media{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse media data")
	}

	// NOTE: to ensure that normalization utilizes the ID field, we set it on the
	// input model before validating. This will override the ID field if specified by
	// the user without returning a readonly error.
	if err = in.Validate(c.Request.Method, id); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "invalid media data")
	}

	if out, err = s.store.RetrieveMedia(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Media)
	}

	// NOTE: normalization occurs in the Validate() method.
	// NOTE: update is PATCH, we only update the fields provided by the client.
	if in.Name != "" {
		out.Name = in.Name
	}
	if in.ContentType != "" {
		out.ContentType = in.ContentType
	}
	if in.Description != "" {
		out.Description = sql.NullString{String: in.Description, Valid: in.Description != ""}
	}

	if err = s.store.UpdateMedia(ctx, out); err != nil {
		return s.ReplyStoreError(err, resource.Media)
	}

	if htmx.TriggerUpdateEvent(c, resource.Media) {
		return nil
	}

	c.JSON(http.StatusOK, api.NewMedia(out))
	return nil
}

// DeleteMedia deletes a media object by ID.
func (s *Server) DeleteMedia(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err   error
		id    ulid.ULID
		media *models.Media
		count int64
	)

	if id, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	if media, err = s.store.RetrieveMedia(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Media)
	}

	if err = s.store.DeleteMedia(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Media)
	}

	if count, err = s.store.CountMediaByChecksum(ctx, media.Checksum); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not check media checksum usage")
	}
	if count == 0 {
		if err = s.blobs.Delete(ctx, media.URI); err != nil && !errors.Is(err, errors.ErrBlobNotFound) {
			return api.Error(http.StatusInternalServerError, err, "could not delete media file")
		}

		if media.ThumbsURI.Valid {
			if err = s.blobs.Delete(ctx, media.ThumbsURI.String); err != nil && !errors.Is(err, errors.ErrBlobNotFound) {
				return api.Error(http.StatusInternalServerError, err, "could not delete media file")
			}
		}
	}

	if htmx.TriggerDeleteEvent(c, resource.Media) {
		return nil
	}

	c.JSON(http.StatusNoContent, nil)
	return nil
}

func (s *Server) SearchMedia(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err         error
		in          *api.MediaSearchQuery
		media       []*models.Media
		out         *api.MediaList
		queryFilter *filter.Filter
	)

	// Parse URL parameters from the input request.
	in = &api.MediaSearchQuery{}
	if err = c.ShouldBindQuery(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse media list query")
	}

	// Create a filter from the query parameters.
	queryFilter = in.Filter(DefaultListOrder)
	if in.ContentType != "" {
		queryFilter.And("content_type", filter.Eq, in.ContentType)
	}
	if !in.Modality.IsZero() {
		queryFilter.And(fmt.Sprintf("modality %s %d", filter.BitAnd, in.Modality), filter.Eq, in.Modality)
	}
	if in.Unknown != nil && *in.Unknown {
		queryFilter.And("content_type", filter.Eq, hmime.UnknownMimeType)
	}
	if !in.CreatedBy.IsZero() {
		queryFilter.And("created_by", filter.Eq, in.CreatedBy)
	}

	if media, err = s.store.SearchMedia(ctx, in.Query, queryFilter); err != nil {
		return s.ReplyStoreError(err, resource.Media)
	}

	out = api.NewMediaList(media, &in.PageQuery)
	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: mediaListTemplate,
		HTMLData: scene.New(c).WithAPIData(out),
	})
	return nil
}

//=============================================================================
// Media Helpers
//=============================================================================

const mediaSniffLen = 512

// resolveMediaCreatedBy returns the authenticated user as created_by when that user
// exists in the local cache. Users are populated by Quarterdeck sync, which may not
// have run yet; in that case we upsert from claims so the media FK is valid. If the
// claims cannot produce a user row, created_by is left NULL (the column is optional).
func (s *Server) resolveMediaCreatedBy(ctx context.Context, claims *auth.Claims, subjectID ulid.ULID) (ulid.NullULID, *errors.HTTPError) {
	createdBy := ulid.NullULID{ULID: subjectID, Valid: true}

	_, err := s.store.RetrieveUser(ctx, sql.Named("id", subjectID))
	if err == nil {
		return createdBy, nil
	}
	if !errors.Is(err, errors.ErrNotFound) && !errors.Is(err, errors.TidalErrNotFound) {
		return ulid.NullULID{}, s.ReplyStoreError(err, resource.User)
	}

	if claims == nil || claims.Name == "" || claims.Email == "" {
		return ulid.NullULID{}, nil
	}

	now := fields.TimeNow()
	user := &models.User{
		BaseModel: tidal.BaseModel{ID: subjectID, Created: now, Modified: now},
		Name:      claims.Name,
		Email:     claims.Email,
		Avatar:    sql.NullString{String: claims.Gravatar, Valid: claims.Gravatar != ""},
		Cached:    now,
	}
	if err = s.store.CreateUserAsIs(ctx, user); err != nil {
		// Email uniqueness (or another constraint) can still fail; do not block upload.
		return ulid.NullULID{}, nil
	}
	return createdBy, nil
}

// storeMultipartFile stores a multipart file into the blob store and returns a media object.
func (s *Server) storeMultipartFile(ctx context.Context, header *multipart.FileHeader) (media *models.Media, err error) {
	var (
		f      multipart.File
		buffer bytes.Buffer
		stream io.Reader
	)

	if f, err = header.Open(); err != nil {
		return nil, err
	}
	defer f.Close()

	// We need to get the head of the file for later content-type detection, so we
	// copy those bytes then make a multireader to re-attach them to the head of
	// the file stream and tee 2 readers: one for hashing and one for storing.
	if _, err = io.Copy(&buffer, io.LimitReader(f, mediaSniffLen)); err != nil {
		return nil, err
	}
	h := sha256.New()
	stream = io.TeeReader(io.MultiReader(bytes.NewReader(buffer.Bytes()), f), h)

	// Blob storage is content-addressed; duplicate bytes reuse the existing URI.
	media = &models.Media{
		Name: header.Filename,
	}
	if media.URI, err = s.blobs.Put(ctx, stream); err != nil && !errors.Is(err, errors.ErrAlreadyExists) {
		return nil, err
	}

	// Set media attributes after the file has been read
	media.Checksum = h.Sum(nil)
	media.FileSize = header.Size
	if media.ContentType == "" || media.ContentType == hmime.ApplicationOctetStream {
		media.ContentType = hmime.DetectType(buffer.Bytes())
		// Normalize detected content types by removing optional parameters before deriving the media modality.
		// Ex. `text/plain; charset=utf-8` -> `text/plain`
		if detected, parseErr := hmime.Parse(media.ContentType.String()); parseErr == nil {
			media.ContentType = detected.Type
		}
		// Certain media types such as MP4 and STL show up as Application rather than Video and Model respectively
		if media.ContentType == hmime.ApplicationOctetStream {
			media.ContentType = hmime.TypeByExtension(header.Filename)
		}
	}

	// TODO: Better modality detection
	media.Modality = detectModality(media.ContentType)

	return media, nil
}

func detectModality(mimeType hmime.Type) modality.Modality {
	switch {
	case mimeType.IsText():
		return modality.Text
	case mimeType.IsImage():
		return modality.Image
	case mimeType.IsVideo():
		return modality.Video
	case mimeType.IsAudio():
		return modality.Audio
	default:
		return modality.Document
	}
}

// contentDispositionAttachment builds an attachment Content-Disposition value when a
// filename is known. See RFC 2183: https://datatracker.ietf.org/doc/html/rfc2183
func contentDispositionAttachment(filename string) string {
	if filename == "" {
		return ""
	}
	return mime.FormatMediaType("attachment", map[string]string{"filename": filename})
}

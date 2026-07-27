//go:build ignore

// FIXME: (v2-store) media/serve is disabled in default builds until fully migrated.

// Package mediaserve mints short-lived public URLs for [models.Media] rows and
// serves file bytes when a caller presents the matching signed token.
//
// In production, [Init] runs during HTTP server construction before routes are
// registered, wiring [store.Store] and the blob store; [Issue], [Open], and
// [Handler] use that configuration.
package mediaserve

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/blobs"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/ulid"
)

// tracer names the [Issue] span; the HTTP redeem path uses the server-injected tracer in [Handler].
var tracer = otel.Tracer("go.rtnl.ai/endeavor/pkg/media/serve")

//===========================================================================
// Public constants and types
//===========================================================================

// RedeemURLPath is origin-relative path prefix through /v1/media/secure (no trailing slash).
// [Issue] appends one more segment (the download filename), then ?token=...
// It must match the Gin route up to but not including :filename.
const RedeemURLPath = "/v1/media/secure"

// IssueRequest describes how to mint a new temporary link for a Media row.
type IssueRequest struct {
	// MediaID identifies the file row to stream when the link is used.
	MediaID ulid.ULID
	// TTL is how long the link stays valid (starts at issue time).
	TTL time.Duration
	// MaxUses caps how many successful GETs may run; zero defaults to 1.
	MaxUses int
}

// OpenResult is the payload returned after a successful redeem, before the HTTP
// layer streams bytes to the client.
type OpenResult struct {
	// ReadCloser streams the file bytes; the caller must close it after reading.
	ReadCloser io.ReadCloser
	// ContentType is taken from the Media row for the Content-Type response header.
	ContentType string
	// FileName is taken from the Media row for Content-Disposition when set.
	FileName string
	// Redemption carries grant and use accounting for logs and traces (no raw token).
	Redemption *models.Redemption
}

//===========================================================================
// Lifecycle and configuration
//===========================================================================

// deps holds the application store, blob store, and URL prefix set by [Init] for use by
// [Issue], [Open], and [Handler].
type deps struct {
	baseURL string
	st      store.Store
	blobs   blobs.Store
}

var configured *deps

// mustDeps returns configured runtime state or panics if [Init] was not called.
func mustDeps() *deps {
	if configured == nil {
		panic("mediaserve: Init was not called")
	}
	return configured
}

// Init configures the package for [Issue], [Open], and [Handler].
func Init(origin string, st store.Store, blobStore blobs.Store) {
	o := strings.TrimRight(strings.TrimSpace(origin), "/")
	if o == "" {
		panic("mediaserve: origin cannot be empty")
	}
	configured = &deps{
		baseURL: o + RedeemURLPath,
		st:      st,
		blobs:   blobStore,
	}
}

// BaseURL returns the absolute download URL prefix (origin plus [RedeemURLPath]) after [Init].
func BaseURL() string {
	return mustDeps().baseURL
}

//===========================================================================
// Issue / Open
//===========================================================================

// Issue creates a grant row and returns the absolute GET URL for downloading that media
// (filename in the path, verification token in the query string).
func Issue(ctx context.Context, req IssueRequest) (downloadURL string, err error) {
	d := mustDeps()

	// Reject invalid input before touching the store or minting tokens.
	if req.MediaID.IsZero() {
		return "", fmt.Errorf("mediaserve: %w", errors.ErrMissingID)
	}

	ctx, span, endSpan := teltrace.StartSpan(ctx, tracer, "mediaserve.issue",
		trace.WithAttributes(
			attrs.Duration("mediaserve.grant.ttl", req.TTL),
			attrs.ULID(resource.Media, req.MediaID),
		))
	defer func() { endSpan("mediaserve issue finished", err) }()

	// Load media first so we never persist a grant when the row is missing, and so the URL path can include the stored file name.
	media, err := d.st.RetrieveMedia(ctx, req.MediaID)
	if err != nil {
		return "", err
	}

	// Mint a new grant row and return the public verification token.
	row, publicToken, err := models.NewGrant(enum.GrantKindMediaServe, req.MediaID, req.TTL, req.MaxUses)
	if err != nil {
		return "", fmt.Errorf("mediaserve: %w", err)
	}

	// Persist the signed server token.
	if err = d.st.CreateGrant(ctx, row); err != nil {
		return "", err
	}
	span.SetAttributes(attrs.Int("mediaserve.grant.max_uses", row.MaxUses))

	// Path-escape the filename segment; query-escape the token for safe URLs.
	return fmt.Sprintf("%s/%s?token=%s", d.baseURL, url.PathEscape(media.Name), url.QueryEscape(publicToken)), nil
}

// Open validates the token, updates use counts, and opens the blob stream.
func Open(ctx context.Context, rawToken string) (*OpenResult, error) {
	if strings.TrimSpace(rawToken) == "" {
		return nil, ErrLinkUnavailable
	}
	d := mustDeps()

	// Redeem runs in a transaction with row lock so concurrent GETs cannot overspend max_uses.
	redemption, err := d.st.RedeemGrant(ctx, rawToken)
	if err != nil {
		if mapped := classifyRedeem(err); mapped != nil {
			// Underlying grant failures are logged in [postgres.Tx.RedeemGrant].
			return nil, mapped
		}
		return nil, err
	}

	// Only media-serve grants are supported here.
	if redemption.ResourceType != enum.GrantKindMediaServe {
		teltrace.AddSpanEvent(ctx, "mediaserve.open.unsupported_grant_kind",
			attrs.String("mediaserve.grant.kind", redemption.ResourceType.String()))
		return nil, fmt.Errorf("mediaserve: unsupported grant kind %s", redemption.ResourceType.String())
	}

	// Load media metadata for response headers and the blob URI.
	media, err := d.st.RetrieveMedia(ctx, redemption.ResourceID)
	if err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			teltrace.RecordMaskedFailure(ctx, "mediaserve.open.masked", "media_not_found", err)
			return nil, ErrLinkUnavailable
		}
		return nil, err
	}

	// Open the blob stream; a missing object is treated like an unavailable link for callers.
	rc, err := d.blobs.Get(ctx, media.URI)
	if err != nil {
		if errors.Is(err, errors.ErrBlobNotFound) {
			teltrace.RecordMaskedFailure(ctx, "mediaserve.open.masked", "blob_not_found", err)
			return nil, ErrLinkUnavailable
		}
		return nil, err
	}

	return &OpenResult{
		ReadCloser:  rc,
		ContentType: media.ContentType.String(),
		FileName:    media.Name,
		Redemption:  redemption,
	}, nil
}

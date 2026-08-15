package oauth

import (
	"context"
	"log/slog"

	"go.rtnl.ai/endeavor/pkg/coffer/namespace"

	"go.rtnl.ai/endeavor/pkg/coffer/credentials"
	"go.rtnl.ai/tidal/conn"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/rlog"
)

//=============================================================================
// Repository
//=============================================================================

// Repository is the transaction-scoped implementation seam for OAuth
// persistence.
type Repository struct {
	tx conn.Tx
}

// NewRepository constructs an OAuth repository over an existing store
// transaction.
func NewRepository(tx conn.Tx) *Repository {
	return &Repository{tx: tx}
}

var (
	_ Storage   = (*Repository)(nil)
	_ FlowStore = (*Repository)(nil)
)

// deleteOAuthSecret removes an encrypted OAuth secret when no database row
// still references it, logging cleanup failures for later administrative repair.
func deleteOAuthSecret(ctx context.Context, id ulid.ULID) {
	if err := credentials.DeleteUnlessFK(ctx, namespace.OAuthCredentials, id); err != nil {
		rlog.WarnAttrs(ctx, "OAuth secret cleanup failed",
			slog.String("secret_id", id.String()),
			slog.Any("error", err),
		)
	}
}

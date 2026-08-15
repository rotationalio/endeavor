package oauth

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/coffer/credentials"
	"go.rtnl.ai/endeavor/pkg/coffer/namespace"
	"go.rtnl.ai/tidal/conn"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Repository
//=============================================================================

// Repository is the transaction-scoped implementation seam for OAuth
// persistence.
type Repository struct {
	tx        conn.Tx
	secrets   *credentials.Transaction
	secretErr error
}

// NewRepository constructs an OAuth repository over an existing store
// transaction.
func NewRepository(tx conn.Tx) *Repository {
	secrets, err := credentials.NewTransaction(tx)
	return &Repository{tx: tx, secrets: secrets, secretErr: err}
}

var (
	_ Storage   = (*Repository)(nil)
	_ FlowStore = (*Repository)(nil)
)

func (r *Repository) transactionSecrets() (*credentials.Transaction, error) {
	if r.secretErr != nil {
		return nil, r.secretErr
	}
	return r.secrets, nil
}

func (r *Repository) deleteOAuthSecret(ctx context.Context, id ulid.ULID) error {
	secrets, err := r.transactionSecrets()
	if err != nil {
		return err
	}
	return secrets.DeleteUnlessFK(ctx, namespace.OAuthCredentials, id)
}

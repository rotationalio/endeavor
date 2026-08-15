package coffer

import (
	"context"
	"database/sql"
	"time"

	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

// CofferSecretStore provides the CRUD and CAS operations required for encrypted
// secret rows.
type CofferSecretStore interface {
	CreateCofferSecret(ctx context.Context, row *models.CofferSecret) error
	RetrieveCofferSecret(ctx context.Context, namespace string, id ulid.ULID) (*models.CofferSecret, error)
	UpdateCofferSecret(ctx context.Context, row *models.CofferSecret) error
	DeleteCofferSecret(ctx context.Context, namespace string, id ulid.ULID) error
	CompareAndSwapCofferSecret(ctx context.Context, namespace string, id ulid.ULID, oldCipher, newCipher, newKeyID []byte) error
}

// CofferSecretQueryStore provides listing and counting for encrypted secret rows.
type CofferSecretQueryStore interface {
	ListCofferSecrets(ctx context.Context, f filter.ListFilter) ([]*models.CofferSecret, error)
	CountCofferSecrets(ctx context.Context, f filter.ListFilter) (int64, error)
}

// CofferKeyStore provides persistence and locking for Coffer key rows.
type CofferKeyStore interface {
	ListCofferKeys(ctx context.Context, f filter.ListFilter) ([]*models.CofferKey, error)
	CreateCofferKey(ctx context.Context, row *models.CofferKey) error
	RetrieveCofferKey(ctx context.Context, keyID []byte) (*models.CofferKey, error)
	UpdateCofferKey(ctx context.Context, row *models.CofferKey) error
	MarkCofferKeyRetired(ctx context.Context, keyID []byte, retiredAt time.Time) error
	LockCofferTables(ctx context.Context) error
}

// CofferTransactionStore provides transaction control for Coffer operations.
type CofferTransactionStore interface {
	Begin(ctx context.Context, opts *sql.TxOptions) (*store.Txn, error)
	BeginReadOnly(ctx context.Context) (*store.Txn, error)
}

// CofferStore is the complete Coffer backend contract.
type CofferStore interface {
	CofferSecretStore
	CofferSecretQueryStore
	CofferKeyStore
	CofferTransactionStore
}

// keyIDFilter builds a filter matching coffer rows by key_id.
func keyIDFilter(keyID []byte) filter.ListFilter {
	return filter.Where("key_id", filter.Eq, keyID)
}

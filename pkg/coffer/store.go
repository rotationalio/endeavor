package coffer

import (
	"context"
	"database/sql"
	"time"

	storev2 "go.rtnl.ai/endeavor/pkg/storev2"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

// CofferStore is the storev2 contract required by pkg/coffer.
type CofferStore interface {
	// --- CofferSecret ---

	ListCofferSecrets(ctx context.Context, f filter.ListFilter) ([]*models.CofferSecret, error)
	CreateCofferSecret(ctx context.Context, row *models.CofferSecret) error
	RetrieveCofferSecret(ctx context.Context, namespace string, id ulid.ULID) (*models.CofferSecret, error)
	UpdateCofferSecret(ctx context.Context, row *models.CofferSecret) error
	DeleteCofferSecret(ctx context.Context, namespace string, id ulid.ULID) error
	CountCofferSecrets(ctx context.Context, f filter.ListFilter) (int64, error)
	CompareAndSwapCofferSecret(ctx context.Context, namespace string, id ulid.ULID, oldCipher, newCipher, newKeyID []byte) error

	// --- CofferKey ---

	ListCofferKeys(ctx context.Context, f filter.ListFilter) ([]*models.CofferKey, error)
	CreateCofferKey(ctx context.Context, row *models.CofferKey) error
	RetrieveCofferKey(ctx context.Context, keyID []byte) (*models.CofferKey, error)
	UpdateCofferKey(ctx context.Context, row *models.CofferKey) error
	MarkCofferKeyRetired(ctx context.Context, keyID []byte, retiredAt time.Time) error
	LockCofferTables(ctx context.Context) error

	// --- Transaction control ---

	Begin(ctx context.Context, opts *sql.TxOptions) (*storev2.Txn, error)
	BeginReadOnly(ctx context.Context) (*storev2.Txn, error)
}

// keyIDFilter builds a filter matching coffer rows by key_id.
func keyIDFilter(keyID []byte) filter.ListFilter {
	return (&filter.Filter{}).Where("key_id", filter.Eq, keyID)
}

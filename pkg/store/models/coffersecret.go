package models

import (
	"fmt"
	"strings"
	"time"

	"go.rtnl.ai/ulid"
)

//=============================================================================
// CofferSecret
//=============================================================================

// CofferSecret stores opaque v1 envelope ciphertext for a logical secret keyed by (namespace, id).
type CofferSecret struct {
	Namespace  string
	ID         ulid.ULID
	Ciphertext []byte
	KeyID      []byte
	Created    time.Time
	Modified   time.Time
}

// CofferSecret implements [Model].
var _ Model = (*CofferSecret)(nil)

// Prepare stamps timestamps for insert (created + modified) or touch modified
// on update. ID is required to be created prior to calling Prepare.
func (v *CofferSecret) Prepare() (created bool, err error) {
	if v.ID.IsZero() {
		return false, fmt.Errorf("coffer secret: id is required")
	}
	now := time.Now().UTC()
	if v.Created.IsZero() {
		v.Created = now
		v.Modified = now
		return true, nil
	}
	v.Modified = now
	return false, nil
}

// Scan reads one coffer_secrets row in registry column order.
func (v *CofferSecret) Scan(s Scanner) error {
	return s.Scan(
		&v.Namespace,
		&v.ID,
		&v.Ciphertext,
		&v.KeyID,
		&v.Created,
		&v.Modified,
	)
}

// Params returns INSERT bind values matching the coffer_secrets table definition.
func (v *CofferSecret) Params() []any {
	return []any{
		v.Namespace,
		v.ID,
		v.Ciphertext,
		v.KeyID,
		v.Created,
		v.Modified,
	}
}

// UpdateParams returns bind values for ciphertext-only updates keyed by namespace and id.
func (v *CofferSecret) UpdateParams() []any {
	return []any{
		v.Ciphertext,
		v.KeyID,
		v.Modified,
		v.Namespace,
		v.ID,
	}
}

//=============================================================================
// CofferSecretCursor
//=============================================================================

// CofferSecretCursor filters results for [store.CofferStore.ListSecrets] and
// [store.CofferStore.CountSecrets]. Limit, when > 0, caps the number of rows
// returned by ListSecrets; CountSecrets ignores Limit.
type CofferSecretCursor struct {
	Namespace *string // when set, filter by namespace
	KeyID     []byte  // when non-empty, filter by key_id (used by coffer retire)
	Limit     int     // when > 0, caps the number of rows returned by ListSecrets
}

// Where renders the cursor's filters as a SQL WHERE clause (including the
// leading " WHERE " when there is at least one condition) and the matching
// positional arguments. startArg is the first $N placeholder index the
// caller wants to use (typically 1). Returns ("", nil) when the cursor is
// nil or has no filters set.
func (c *CofferSecretCursor) Where(startArg int) (sql string, args []any) {
	if c == nil {
		return "", nil
	}
	var conds []string
	if c.Namespace != nil {
		conds = append(conds, fmt.Sprintf("namespace = $%d", startArg+len(args)))
		args = append(args, *c.Namespace)
	}
	if len(c.KeyID) > 0 {
		conds = append(conds, fmt.Sprintf("key_id = $%d", startArg+len(args)))
		args = append(args, c.KeyID)
	}
	if len(conds) == 0 {
		return "", nil
	}
	return " WHERE " + strings.Join(conds, " AND "), args
}

//=============================================================================
// CofferSecretPage
//=============================================================================

// CofferSecretPage is the result returned by [store.CofferStore.ListSecrets].
type CofferSecretPage struct {
	Page
	Secrets []*CofferSecret
}

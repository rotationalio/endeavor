package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/endeavor/pkg/store/txn"
)

// Iterate runs [OnIterate] or panics if unset.
func (t *Tx) Iterate(ctx context.Context, table string, v txn.RowVisitor) error {
	t.incCall("Iterate")
	mustOn("OnIterate", t.OnIterate)
	return t.OnIterate(ctx, table, v)
}

// Load runs [OnLoad] or panics if unset.
func (t *Tx) Load(ctx context.Context, table string, mode txn.RestoreMode, m models.Model) error {
	t.incCall("Load")
	mustOn("OnLoad", t.OnLoad)
	return t.OnLoad(ctx, table, mode, m)
}

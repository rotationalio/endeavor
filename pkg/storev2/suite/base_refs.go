package suite

import (
	"context"
	"fmt"
	"path/filepath"
	"runtime"

	"go.rtnl.ai/tidal/conn"
	"go.rtnl.ai/tidal/suite/fixtures"
)

// ApplyBaseRefs loads shared FK fixture rows for provider.
func ApplyBaseRefs(ctx context.Context, db conn.Beginner, provider string) error {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return fmt.Errorf("suite: could not resolve testdata directory")
	}

	path := filepath.Join(filepath.Dir(file), "testdata", provider, "base_refs.sql")
	return fixtures.Fixture(path).Apply(ctx, db, "test")
}

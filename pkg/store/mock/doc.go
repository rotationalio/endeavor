// Package mock provides the [Store] and [Tx] test doubles for stubbing the
// data store in tests. Each public method requires a matching "On" function
// field; if the hook is nil, the call panics. Every [Store] and [Tx] API
// (including [Store.Close], [Store.Begin], [Tx.Commit], and [Tx.Rollback])
// increments a per-method counter. Use [Store.AssertCalls] and
// [Tx.AssertCalls] with a key equal to the Go method name (e.g. "ListAgents",
// "ListIntegrations") or the [Close] / [Begin] / [Commit] / [Rollback] constants
// for commit/close/begin.
//
// # The Store type
//
// Use [Open] (typically with DSN "mock://") to obtain a [*Store], then set the
// On… callbacks for the APIs the test will exercise. When the same instance
// is shared with background work (HTTP + Radish, or similar), wire hooks with
// [Store.PatchCallbacks] or [Store.WithReset] so the exclusive lock is held
// while you assign fields or [Store.Reset] clears them; otherwise a goroutine
// can race your assignments. [Store.WithReset] is [Store.Reset] plus a callback: it clears
// all hooks and the call map, then runs your function to install a fresh graph.
// [Store.AssertCalls] can assert how often [Store.Close] and [Store.Begin]
// were called.
//
// The default [Store.Begin] (when [Store.OnBegin] is nil) returns a [*Tx] with
// the given transaction options; see "The Tx type" below.
//
// # The Tx type
//
// A [*Tx] is returned from [NewTx] for tests that embed a transaction mock, or
// from [Store.Begin] when the store is not using [Store.OnBegin]. Set
// [Tx.OnCommit] and [Tx.OnRollback] to observe the lifecycle. Domain methods
// (ListAgents, RetrieveTask, and so on) are implemented on [*Tx] in the other
// files in this package; each needs its On field set, same as [Store]. Use
// [Tx.AssertCalls], [Tx.AssertCommit], and the related assert helpers in tests;
// [Tx.Reset] clears hooks and the call count map.
//
// The following is from a typical _test.go file (ellipses indicate fixture data);
// note the import path for your module:
//
//	import (
//		"context"
//		"testing"
//		"go.rtnl.ai/endeavor/pkg/store/dsn"
//		"go.rtnl.ai/endeavor/pkg/store/mock"
//		"go.rtnl.ai/endeavor/pkg/store/models/v1"
//	)
//
//	func TestExample(t *testing.T) {
//		uri, _ := dsn.Parse("mock://")
//		s, err := mock.Open(uri)
//		if err != nil {
//			t.Fatal(err)
//		}
//		// Use PatchCallbacks (or WithReset) if anything may run in parallel
//		// with the store (background job, other goroutine, Reset in another test).
//		s.PatchCallbacks(func(m *mock.Store) {
//			m.OnListIntegrations = func(_ context.Context, c *models.ULIDCursor) (*models.IntegrationsPage, error) {
//				_ = c
//				return &models.IntegrationsPage{Integrations: nil}, nil
//			}
//		})
//		_, _ = s.ListIntegrations(t.Context(), &models.ULIDCursor{})
//		// A standalone transaction, or use s.Begin in your scenario:
//		tx := mock.NewTx(nil)
//		tx.OnCommit = func() error { return nil }
//		if err := tx.Commit(); err != nil {
//			t.Fatal(err)
//		}
//		tx.AssertCommit(t)
//	}
package mock

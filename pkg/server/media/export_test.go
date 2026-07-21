//go:build legacy_v1

// FIXME: (v2-store) media/serve is disabled in default builds until fully migrated.

package mediaserve

// ResetForTest clears package configuration set by [Init]. External tests in
// mediaserve_test call this after scenarios that invoke [Init].
func ResetForTest() {
	configured = nil
}

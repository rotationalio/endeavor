package mediaserve

// ResetForTest clears package configuration set by [Init]. External tests in
// mediaserve_test call this after scenarios that invoke [Init].
func ResetForTest() {
	configured = nil
}

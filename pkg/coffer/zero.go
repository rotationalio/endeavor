package coffer

// zero clears sensitive byte buffers owned by coffer.
func zero(b []byte) {
	for i := range b {
		b[i] = 0
	}
}

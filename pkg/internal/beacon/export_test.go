package beacon

// ZipOKForTest exposes archive validation to external tests.
func ZipOKForTest(path string) (bool, error) {
	return zipOK(path)
}

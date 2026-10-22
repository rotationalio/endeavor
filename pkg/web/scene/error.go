package scene

// Error adds an error message to the scene used to render an error page.
func (s Scene) Error(err error) Scene {
	if err == nil {
		s["Error"] = ""
	} else {
		s["Error"] = err.Error()
	}
	return s
}

package web

import "strings"

type CompassData struct {
	Steps        []Step
	CurrentIndex int
}

type Step struct {
	Name        string
	Href        string
	Description string
}

// Set the step names, hrefs, and descriptions.
var compassSteps = []Step{
	{Name: "Provide Context", Href: "/compass", Description: "Share requirements"},
	{Name: "Preview Agent", Href: "/compass/preview", Description: "Review and refine agent details"},
	{Name: "Identify Tasks", Href: "/compass/tasks", Description: "Define tasks and metrics"},
	{Name: "Test Cases", Href: "/compass/testcases", Description: "Select test cases per task"},
	{Name: "Baseline Experiments", Href: "/compass/experiments", Description: "Review pre-configured experiments"},
}

// Get compass stepper data for the current path.
func GetCompassPageData(currentPath string) CompassData {
	return CompassData{
		Steps:        compassSteps,
		CurrentIndex: getStepIndex(currentPath),
	}
}

func getStepIndex(currentHref string) int {
	normalizedPath := strings.TrimSuffix(currentHref, "/")
	for i, step := range compassSteps {
		if step.Href == normalizedPath {
			return i
		}
	}
	return 0
}

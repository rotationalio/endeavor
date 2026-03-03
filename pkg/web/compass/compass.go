package web

import (
	"strings"
)

type CompassData struct {
	Steps        []Step
	CurrentIndex int
	Buttons      ButtonNavigation
}

type Step struct {
	Name        string
	Href        string
	Description string
}

type ButtonNavigation struct {
	BackHref   string
	NextHref   string
	ButtonText string
}

const (
	DefaultBackHref = "/"
	FinalHref       = "/agents"
	FinalButtonText = "Access Agent Workbench"
)

// Set the step names, hrefs, and descriptions.
var compassSteps = []Step{
	{Name: "Provide Context", Href: "/compass", Description: "Share requirements"},
	{Name: "Preview Agent", Href: "/compass/preview", Description: "Review and refine agent details"},
	{Name: "Identify Tasks", Href: "/compass/tasks", Description: "Define tasks and metrics"},
	{Name: "Test Cases", Href: "/compass/testcases", Description: "Select test cases per task"},
	{Name: "Baseline Experiments", Href: "/compass/experiments", Description: "Review pre-configured experiments"},
	{Name: "Set Up Team", Href: "/compass/team", Description: "Invite collaborators (optional)"},
}

// Get compass stepper and button data for the current path.
func GetCompassPageData(currentPath string) CompassData {
	idx := getStepIndex(currentPath)

	compassData := CompassData{
		Steps:        compassSteps,
		CurrentIndex: idx,
		Buttons:      getButtonNavigation(idx),
	}

	return compassData
}

func getButtonNavigation(idx int) ButtonNavigation {
	nav := ButtonNavigation{}

	if idx == 0 {
		nav.BackHref = DefaultBackHref
	} else {
		nav.BackHref = compassSteps[idx-1].Href
	}

	if idx == len(compassSteps)-1 {
		nav.NextHref = FinalHref
		nav.ButtonText = FinalButtonText
	} else {
		nav.NextHref = compassSteps[idx+1].Href
		nav.ButtonText = compassSteps[idx+1].Name
	}

	return nav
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

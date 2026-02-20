package web

import (
	"strings"
)

type ButtonNavigation struct {
	BackHref   string
	NextHref   string
	ButtonText string
}

type Step struct {
	Name string
	Href string
}

const (
	DefaultBackHref = "/"
	FinalHref       = "/agents"
	FinalButtonText = "Access Agent Workbench"
)

// Set the step name and href.
var compassSteps = []Step{
	{Name: "Provide Context", Href: "/compass"},
	{Name: "Preview Agent", Href: "/compass/preview"},
	{Name: "Identify Tasks", Href: "/compass/tasks"},
	{Name: "Test Cases", Href: "/compass/testcases"},
	{Name: "Baseline Experiments", Href: "/compass/experiments"},
	{Name: "Set up Team", Href: "/compass/team"},
}

func GetCompassButtonNavigation(currentHref string) ButtonNavigation {
	idx := getStepIndex(currentHref)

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

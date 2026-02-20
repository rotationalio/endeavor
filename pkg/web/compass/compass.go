package web

// CompassButtons holds Back/Next hrefs for the compass.buttons template (labels are always "Back" / "Next").
type Navigation struct {
	BackHref   string
	NextHref   string
	ButtonText string
}

type Step struct {
	Name string
	Href string
}

// compassFirstStepBackHref is the Back button target when on the first compass step (e.g. "/" for home).
const (
	DefaultBackHref = "/"
	FinalHref       = "/agents"
	FinalButtonText = "Access Agent Workbench"
)

// compassSteps is the ordered list of compass step URLs. Add or edit hrefs here only.
var compassSteps = []Step{
	{Name: "Provide Context", Href: "/compass"},
	{Name: "Preview Agent", Href: "/compass/preview"},
	{Name: "Identify Tasks", Href: "/compass/tasks"},
	{Name: "Test Cases", Href: "/compass/testcases"},
	{Name: "Baseline Experiments", Href: "/compass/experiments"},
	{Name: "Set up Team", Href: "/compass/team"},
}

func GetCompassNavigation(currentHref string) Navigation {
	idx := getStepIndex(currentHref)

	nav := Navigation{}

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
	for i, step := range compassSteps {
		if step.Href == currentHref {
			return i
		}
	}
	return 0
}

package horizon_test

import (
	"errors"
	"io/fs"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/semver"
)

func PrepareFixtures(t *testing.T) {
	t.Helper()
	if !FileExists("testdata/travel.zip") {
		require.NoError(t, CreateCompass())
	}
}

func FileExists(path string) bool {
	_, err := os.Stat(path)
	return !errors.Is(err, fs.ErrNotExist)
}

func CreateCompass() (err error) {
	var out *horizon.File
	if out, err = horizon.Open("testdata/travel.zip", horizon.ModeWrite); err != nil {
		return err
	}

	if err = out.Agent(travelAgent); err != nil {
		return err
	}

	if err = out.Task(travelTasks...); err != nil {
		return err
	}

	return out.Close()
}

var travelAgent = &horizon.Agent{
	ID:          ulid.MustParse("01KN8FTBB5ZTMT99E6Q2EVJNWT"),
	Slug:        "travel-agent",
	Name:        "Travel Agent",
	Description: "Travel Agent is a tool for navigating the globe in comfort.",
	Environments: horizon.Environments{
		{
			ID:      ulid.MustParse("01KN8FVDAZRD1G89TQJ9QQCCZC"),
			Slug:    "",
			Name:    "Production",
			Version: semver.MustParse("1.0.0"),
			Tasks: []horizon.TaskVersion{
				{
					ID:      ulid.MustParse("01KN8FXANHMK4HAKKH0T4BKJP6"),
					Slug:    "relevant-flights",
					Version: semver.MustParse("1.0.0"),
				},
				{
					ID:      ulid.MustParse("01KN8G5XDYDY09PBB3NWB331VK"),
					Slug:    "rank-by-comfort",
					Version: semver.MustParse("1.0.0"),
				},
				{
					ID:      ulid.MustParse("01KN8G6QN7TR3VVT7CFNZ88H77"),
					Slug:    "propose-itineraries",
					Version: semver.MustParse("1.0.0"),
				},
			},
		},
		{
			ID:      ulid.MustParse(""),
			Slug:    "dev",
			Name:    "Development",
			Version: semver.MustParse("1.1.0"),
			Tasks: []horizon.TaskVersion{
				{
					ID:      ulid.MustParse("01KN8FXANHMK4HAKKH0T4BKJP6"),
					Slug:    "relevant-flights",
					Version: semver.MustParse("1.0.0"),
				},
				{
					ID:      ulid.MustParse("01KN8GADJYPMTQN5VNFC3NEW2E"),
					Slug:    "rank-by-comfort",
					Version: semver.MustParse("1.1.0"),
				},
				{
					ID:      ulid.MustParse("01KN8G5XDYDY09PBB3NWB331VK"),
					Slug:    "rank-by-comfort",
					Version: semver.MustParse("1.0.0"),
				},
				{
					ID:      ulid.MustParse("01KN8G6QN7TR3VVT7CFNZ88H77"),
					Slug:    "propose-itineraries",
					Version: semver.MustParse("1.0.0"),
				},
			},
		},
	},
}

var travelTasks = []*horizon.Task{
	{
		ID:          ulid.MustParse("01KN8FXANHMK4HAKKH0T4BKJP6"),
		Slug:        "relevant-flights",
		Name:        "Relevant Flights",
		Description: "Find a series of flights that meet the user's preferences and rank according to price.",
		Version:     semver.MustParse("1.0.0"),
	},
	{
		ID:          ulid.MustParse("01KN8GADJYPMTQN5VNFC3NEW2E"),
		Slug:        "rank-by-comfort",
		Name:        "Rank by Comfort",
		Description: "Given a list of flights, rank them according to a comfort metric described by airport, flight, and aircraft information.",
		Version:     semver.MustParse("1.1.0"),
	},
	{
		ID:          ulid.MustParse("01KN8G5XDYDY09PBB3NWB331VK"),
		Slug:        "rank-by-comfort-simple",
		Name:        "Rank by Comfort",
		Description: "Given a list of flights, rank them according to a comfort metric based on flight duration and number of layovers.",
		Version:     semver.MustParse("1.0.0"),
	},
	{
		ID:          ulid.MustParse("01KN8G6QN7TR3VVT7CFNZ88H77"),
		Slug:        "propose-itineraries",
		Name:        "Propose Itineraries",
		Description: "Given a list of flights ranked by comfort and price, propose 2-3 options of itineraries for the user to evaluate.",
		Version:     semver.MustParse("1.0.0"),
	},
}

package mcp

import (
	"slices"
	"strings"

	"go.rtnl.ai/endeavor/pkg/server/mcp/tools"
)

// Summarizes a registered server's route and tool names for package tests.
type Registration struct {
	Route string
	Tools []tools.Name
}

// Returns the registered routes and their respective tool names for package tests.
func RegisteredServers() []Registration {
	packageState.RLock()
	defer packageState.RUnlock()

	registrations := make([]Registration, 0, len(packageState.servers))
	for _, server := range packageState.servers {
		registration := Registration{Route: server.route, Tools: make([]tools.Name, 0, len(server.registry))}
		for _, tool := range server.registry {
			registration.Tools = append(registration.Tools, tool.Name)
		}
		registrations = append(registrations, registration)
	}
	slices.SortFunc(registrations, func(left, right Registration) int {
		return strings.Compare(left.Route, right.Route)
	})
	return registrations
}

// Returns the sorted, unique tool names across registered servers for package tests.
func RegisteredTools() []tools.Name {
	set := make(map[tools.Name]struct{})
	for _, registration := range RegisteredServers() {
		for _, name := range registration.Tools {
			set[name] = struct{}{}
		}
	}
	names := make([]tools.Name, 0, len(set))
	for name := range set {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

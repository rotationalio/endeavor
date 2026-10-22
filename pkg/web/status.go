package web

import "go.rtnl.ai/horizon/provider"

// providerStatusDisplay contains Endeavor-specific presentation for a Horizon provider status.
type providerStatusDisplay struct {
	BadgeColor string
	Icon       string
	Label      string
}

var providerStatusDisplays = map[provider.Status]providerStatusDisplay{
	provider.StatusUnknown: {
		BadgeColor: "badge rounded-pill badge-subtle-secondary",
		Icon:       "far fa-fw fa-question-circle",
		Label:      "Unknown Status",
	},
	provider.StatusPending: {
		BadgeColor: "badge rounded-pill badge-subtle-info",
		Icon:       "fas fa-fw fa-hourglass-start",
		Label:      "Pending",
	},
	provider.StatusDisabled: {
		BadgeColor: "badge rounded-pill badge-subtle-secondary",
		Icon:       "fas fa-fw fa-ban",
		Label:      "Disabled",
	},
	provider.StatusDisconnected: {
		BadgeColor: "badge rounded-pill badge-subtle-secondary",
		Icon:       "fas fa-fw fa-plug",
		Label:      "Disconnected",
	},
	provider.StatusInitializing: {
		BadgeColor: "badge rounded-pill badge-subtle-warning",
		Icon:       "fas fa-fw fa-spinner",
		Label:      "Initializing",
	},
	provider.StatusConnected: {
		BadgeColor: "badge rounded-pill badge-subtle-success",
		Icon:       "far fa-fw fa-check-circle",
		Label:      "Connected",
	},
	provider.StatusError: {
		BadgeColor: "badge rounded-pill badge-subtle-danger",
		Icon:       "far fa-fw fa-circle-xmark",
		Label:      "Error Connecting",
	},
	provider.StatusAuthRequired: {
		BadgeColor: "badge rounded-pill badge-subtle-warning",
		Icon:       "fas fa-fw fa-key",
		Label:      "Sign-In Required",
	},
	provider.StatusRegRequired: {
		BadgeColor: "badge rounded-pill badge-subtle-warning",
		Icon:       "far fa-fw fa-id-card",
		Label:      "Application Registration Required",
	},
}

// providerStatusView returns the local display values for a Horizon provider status.
func providerStatusView(status provider.Status) providerStatusDisplay {
	if display, ok := providerStatusDisplays[status]; ok {
		return display
	}
	return providerStatusDisplays[provider.StatusUnknown]
}

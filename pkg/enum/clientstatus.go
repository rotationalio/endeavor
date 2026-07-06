package enum

//go:generate enumify -names clientStatusNames

type ClientStatus uint8

const (
	ClientStatusUnknown ClientStatus = iota
	ClientStatusPending
	ClientStatusDisabled
	ClientStatusDisconnected
	ClientStatusInitializing
	ClientStatusConnected
	ClientStatusError
	ClientStatusAuthRequired
	ClientStatusRegRequired
)

var clientStatusNames = [][]string{
	// Names (parse / string representation)
	{
		"unknown",
		"pending",
		"disabled",
		"disconnected",
		"initializing",
		"connected",
		"error",
		"auth_required",
		"reg_required",
	},
	// Pill badge style tokens (without "badge rounded-pill " prefix; added in BadgeColor)
	{
		"badge-subtle-secondary",
		"badge-subtle-info",
		"badge-subtle-secondary",
		"badge-subtle-secondary",
		"badge-subtle-warning",
		"badge-subtle-success",
		"badge-subtle-danger",
		"badge-subtle-warning",
		"badge-subtle-warning",
	},
	// Font Awesome icon classes (full class strings; far vs fas matches bundled FA subset)
	{
		"far fa-fw fa-question-circle",
		"far fa-fw fa-clock",
		"fas fa-fw fa-ban",
		"fas fa-fw fa-plug",
		"fas fa-fw fa-spinner",
		"far fa-fw fa-check-circle",
		"far fa-fw fa-circle-xmark",
		"fas fa-fw fa-key",
		"far fa-fw fa-id-card",
	},
	// English UI labels ([IntegrationStatus.Label])
	{
		"Unknown status",
		"Pending connection",
		"Disabled",
		"Disconnected",
		"Initializing connection",
		"Connected",
		"Error connecting",
		"Sign-in required",
		"Application registration required",
	},
}

// BadgeColor returns the CSS class for the badge display of this IntegrationStatus.
func (s ClientStatus) BadgeColor() string {
	if s >= ClientStatus(len(clientStatusNames[1])) {
		return "badge rounded-pill " + clientStatusNames[1][0]
	}
	return "badge rounded-pill " + clientStatusNames[1][s]
}

// Icon returns the Font Awesome icon class for this IntegrationStatus.
func (s ClientStatus) Icon() string {
	if s >= ClientStatus(len(clientStatusNames[2])) {
		return clientStatusNames[2][0]
	}
	return clientStatusNames[2][s]
}

// Label returns a short English phrase for displaying this IntegrationStatus in the UI.
// Labels live in integrationStatusNames[3]; [ClientStatus.String] (row 0) remains the stable machine representation.
func (s ClientStatus) Label() string {
	row := clientStatusNames[3]
	if s >= ClientStatus(len(row)) {
		return row[ClientStatusUnknown]
	}
	return row[s]
}

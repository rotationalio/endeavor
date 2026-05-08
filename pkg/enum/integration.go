package enum

//go:generate enumify -names integrationStatusNames

type IntegrationStatus uint8

const (
	IntegrationStatusUnknown IntegrationStatus = iota
	IntegrationStatusPending
	IntegrationStatusDisabled
	IntegrationStatusDisconnected
	IntegrationStatusInitializing
	IntegrationStatusConnected
	IntegrationStatusError
	IntegrationStatusAuthRequired
	IntegrationStatusRegRequired
)

var integrationStatusNames = [][]string{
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
func (s IntegrationStatus) BadgeColor() string {
	if s >= IntegrationStatus(len(integrationStatusNames[1])) {
		return "badge rounded-pill " + integrationStatusNames[1][0]
	}
	return "badge rounded-pill " + integrationStatusNames[1][s]
}

// Icon returns the Font Awesome icon class for this IntegrationStatus.
func (s IntegrationStatus) Icon() string {
	if s >= IntegrationStatus(len(integrationStatusNames[2])) {
		return integrationStatusNames[2][0]
	}
	return integrationStatusNames[2][s]
}

// Label returns a short English phrase for displaying this IntegrationStatus in the UI.
// Labels live in integrationStatusNames[3]; [IntegrationStatus.String] (row 0) remains the stable machine representation.
func (s IntegrationStatus) Label() string {
	row := integrationStatusNames[3]
	if s >= IntegrationStatus(len(row)) {
		return row[IntegrationStatusUnknown]
	}
	return row[s]
}

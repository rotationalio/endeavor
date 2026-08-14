package oauth

//=============================================================================
// Registration Type
//=============================================================================

//go:generate enumify -names registrationTypeNames

// RegistrationType identifies how an OIDC client registration was obtained.
type RegistrationType uint8

const (
	RegistrationTypeUnknown RegistrationType = iota
	RegistrationTypeManual
	RegistrationTypeDynamic
)

var registrationTypeNames = []string{
	"unknown",
	"manual",
	"dynamic",
}

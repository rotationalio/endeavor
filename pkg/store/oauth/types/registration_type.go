package types

//go:generate enumify -names registrationTypeNames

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

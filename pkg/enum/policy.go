package enum

//go:generate enumify -names policyTypeNames

// PolicyType is the type of policy that is being enforced.
type PolicyType uint8

const (
	PolicyTypeUnknown PolicyType = iota
	PolicyTypeLicense
	PolicyTypeModel
)

var policyTypeNames = []string{
	"unknown",
	"license",
	"model",
}

package enum

//go:generate enumify -names policyTypeNames

// PolicyType is the type of policy that is being enforced.
type PolicyType uint8

const (
	PolicyTypeUnknown PolicyType = iota
	PolicyTypeLicense
	PolicyTypeModel
)

var policyTypeNames = [][]string{
	{
		"unknown",
		"license",
		"model",
	},
	{
		"Unknown",
		"License",
		"Model",
	},
}

func (p PolicyType) DisplayName() string {
	return policyTypeNames[1][p]
}

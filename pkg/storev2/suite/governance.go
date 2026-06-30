package suite

import "go.rtnl.ai/endeavor/pkg/storev2/models"

func NewModelGovernancePolicy() *models.ModelGovernancePolicy {
	return &models.ModelGovernancePolicy{
		Name:        "Open Source Only",
		Description: "Only allows models that are open source to be used in experiments.",
		PolicyType:  "license",
		Constraints: []byte(`["MIT", "Apache-2.0", "GPL-3.0"]`),
	}
}

func UpdateModelGovernancePolicy(policy *models.ModelGovernancePolicy) {
	policy.Name = "Open Source - No Facebook Models"
	policy.Description = "Only allows models that are open source and not developed by Facebook to be used in experiments."
	policy.PolicyType = "license"
	policy.Constraints = []byte(`["MIT", "Apache-2.0", "GPL-3.0", "!llama"]`)
}

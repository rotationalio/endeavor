package utils

type Int32Constraint struct {
	Min *int32 `json:"min,omitempty"`
	Max *int32 `json:"max,omitempty"`
}

func (c *Int32Constraint) IsRestricted(value int32) bool {
	if c.Min != nil && value < *c.Min {
		return true
	}
	if c.Max != nil && value > *c.Max {
		return true
	}
	return false
}

type FloatConstraint struct {
	Min *float64 `json:"min,omitempty"`
	Max *float64 `json:"max,omitempty"`
}

func (c *FloatConstraint) IsRestricted(value float64) bool {
	if c.Min != nil && value < *c.Min {
		return true
	}
	if c.Max != nil && value > *c.Max {
		return true
	}
	return false
}

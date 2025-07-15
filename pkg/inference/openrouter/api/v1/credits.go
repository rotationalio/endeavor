package api

type CreditUsage struct {
	Data struct {
		TotalCredits float64 `json:"total_credits"`
		TotalUsage   float64 `json:"total_usage"`
	} `json:"data"`
}

func (c CreditUsage) RemainingCredits() float64 {
	balance := c.Data.TotalCredits - c.Data.TotalUsage
	if balance < 0 {
		return 0
	}
	return balance
}

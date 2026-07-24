package api

import "go.rtnl.ai/endeavor/pkg/api/v2/paging"

// TODO: this is a placeholder for the actual implementation.
type EvaluationList struct {
	Page        *paging.Page  `json:"page"`
	Metrics     []*Metric     `json:"metrics"`
	Generations []*Generation `json:"generations"`
}

type EvaluationQuery struct {
	paging.PageQuery
}

package api

type LLMSearchQuery struct {
	Provider string `json:"provider,omitempty" url:"provider,omitempty" form:"provider"`
	Slug     string `json:"slug,omitempty" url:"slug,omitempty" form:"slug"`
}

package api

type AudioContext struct {
	Transcript string `json:"transcript"`
}

type DomainExtractionContext struct {
	Document string `json:"document"`
}

type DomainExtractionResponse struct {
	Domain string `json:"domain"`
}

type PreviewAgentContext struct {
	Document string `json:"document"`
	Domain   string `json:"domain"`
}

type PreviewAgentResponse struct {
	BAO *BAO `json:"bao"`
}

package scoring

//go:generate enumify -names formatNames

// Format selects how scores are displayed: list (per-reviewer) or summary (aggregated).
type Format uint8

const (
	FormatList Format = iota
	FormatSummary
)

var formatNames = []string{
	"list",
	"summary",
}

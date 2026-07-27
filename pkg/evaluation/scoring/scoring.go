package scoring

//go:generate enumify -names scoringTable

type Scoring uint8

const (
	Unknown Scoring = iota
	Boolean
	ThreePointLikert
	FivePointLikert
	Categorical
	Numeric
	Ranking
)

var scoringTable = [][]string{
	// Slugs (names of the constants above)
	{
		"unknown",
		"boolean",
		"3-point-likert",
		"5-point-likert",
		"categorical",
		"numeric",
		"ranking",
	},
	// Font Awesome icon classes
	{
		"far fa-fw fa-question-circle",
		"far fa-fw fa-lightbulb",
		"fas fa-fw fa-balance-scale",
		"fas fa-fw fa-star-half-alt",
		"fas fa-fw fa-tags",
		"fas fa-fw fa-hashtag",
		"fas fa-fw fa-list-ol",
	},
}

func (s Scoring) Icon() string {
	return scoringTable[1][s]
}

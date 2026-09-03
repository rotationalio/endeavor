package scoring

import (
	"fmt"
	"math"
	"strconv"
)

// Input holds values displayed in the evaluations table.
// FormatList uses Value. FormatSummary uses Total, RawAverage, and Counts.
// Count keys are stored score strings (e.g. "1", "-1").
// Options supply labels for categorical and ranking scores.
type Input struct {
	Value      float64
	Total      int64
	RawAverage float64
	Counts     map[string]int64
	Options    []Option
}

// Option is a labeled score value for categorical or ranking scoring.
type Option struct {
	Label string
	Value float64
}

// FormatScores formats a score for the list or experiment summary views so that they
// are easier for viewers to understand.
func (s Scoring) FormatScores(format Format, in Input) string {
	switch format {
	case FormatList:
		return s.formatListScore(in)
	case FormatSummary:
		return s.formatSummaryScore(in)
	default:
		return ""
	}
}

// Badge returns the badge class used to style the scores in the evaluations table.
func (s Scoring) Badge(format Format, in Input) string {
	switch format {
	case FormatList:
		return s.formatListBadge(in)
	case FormatSummary:
		return s.formatSummaryBadge(in)
	default:
		return ""
	}
}

func (s Scoring) formatListScore(in Input) string {
	switch s {
	case Boolean:
		return s.formatBoolean(in.Value)
	case ThreePointLikert:
		return s.formatThreePointLikert(in.Value)
	case FivePointLikert:
		return s.formatFivePointLikert(in.Value)
	case Numeric:
		return s.formatNumeric(in.Value)
	case Categorical, Ranking:
		return formatOptionLabel(in.Value, in.Options)
	}
	return ""
}

func (s Scoring) formatSummaryScore(in Input) string {
	switch s {
	case Boolean:
		return s.formatBooleanSummary(in)
	case ThreePointLikert:
		return s.formatThreePointLikertSummary(in)
	case FivePointLikert:
		return s.formatFivePointLikertSummary(in)
	case Numeric:
		return s.formatNumeric(in.RawAverage)
	case Categorical, Ranking:
		return s.formatOptionSummary(in)
	}
	return ""
}

func (s Scoring) formatBooleanSummary(in Input) string {
	if in.Total == 0 {
		return ""
	}
	yesCount := countForValue(in.Counts, 1)
	return fmt.Sprintf("%d/%d - Yes", yesCount, in.Total)
}

func (s Scoring) formatOptionSummary(in Input) string {
	value, _, ok := majorityFromCounts(in.Counts)
	if !ok {
		return ""
	}
	return formatOptionLabel(value, in.Options)
}

func (s Scoring) formatThreePointLikertSummary(in Input) string {
	value, _, ok := majorityFromCounts(in.Counts)
	if !ok {
		return ""
	}
	return fmt.Sprintf("%.0f/2 - %s", value+1, s.formatThreePointLikert(value))
}

func formatOptionLabel(value float64, options []Option) string {
	for _, option := range options {
		if option.Value == value {
			return option.Label
		}
	}
	return ""
}

func (s Scoring) formatFivePointLikertSummary(in Input) string {
	stored := clampFivePointLikert(in.RawAverage)
	rounded := math.Round(stored)
	label := s.formatFivePointLikert(rounded)
	if label == "" {
		return ""
	}
	return fmt.Sprintf("%.1f/4 - %s", normalizeFivePointLikertDisplay(stored), label)
}

// normalizeFivePointLikertDisplay maps stored averages (-2..2) to a 0-4 scale.
func normalizeFivePointLikertDisplay(stored float64) float64 {
	return clampFivePointLikert(stored) + 2
}

// Normalize converts supported scoring values to a common 0..1 scale.
func (s Scoring) Normalize(value float64) float64 {
	switch s {
	case Boolean, Numeric:
		return clamp(value, 0, 1)
	case ThreePointLikert:
		return clamp((value+1)/2, 0, 1)
	case FivePointLikert:
		return clamp((value+2)/4, 0, 1)
	default:
		return value
	}
}

func clamp(value, min, max float64) float64 {
	return math.Min(math.Max(value, min), max)
}

func (s Scoring) formatBoolean(value float64) string {
	if value == 1 {
		return "Yes"
	}
	if value == 0 {
		return "No"
	}
	return ""
}

func (s Scoring) formatThreePointLikert(value float64) string {
	if value == -1 {
		return "Negative"
	}
	if value == 0 {
		return "Neutral"
	}
	if value == 1 {
		return "Positive"
	}
	return ""
}

func (s Scoring) formatFivePointLikert(value float64) string {
	if value == -2 {
		return "Very Negative"
	}
	if value == -1 {
		return "Negative"
	}
	if value == 0 {
		return "Neutral"
	}
	if value == 1 {
		return "Positive"
	}
	if value == 2 {
		return "Very Positive"
	}
	return ""
}

func (s Scoring) formatNumeric(value float64) string {
	return fmt.Sprintf("%.2f%%", value*100)
}

func (s Scoring) formatListBadge(in Input) string {
	switch s {
	case Boolean:
		return s.formatBooleanBadge(in.Value)
	case ThreePointLikert:
		return s.formatThreePointLikertBadge(in.Value)
	case FivePointLikert:
		return s.formatFivePointLikertBadge(in.Value)
	case Numeric:
		return s.formatNumericBadge(in.Value)
	case Categorical, Ranking:
		return s.formatOptionBadge(in.Value, in.Options)
	}
	return ""
}

func (s Scoring) formatSummaryBadge(in Input) string {
	switch s {
	case Boolean:
		return s.formatBooleanSummaryBadge(in)
	case ThreePointLikert:
		return s.formatThreePointLikertSummaryBadge(in)
	case FivePointLikert:
		return s.formatFivePointLikertSummaryBadge(in)
	case Numeric:
		return s.formatNumericBadge(in.RawAverage)
	case Categorical, Ranking:
		return s.formatOptionSummaryBadge(in)
	}
	return ""
}

func (s Scoring) formatOptionSummaryBadge(in Input) string {
	value, _, ok := majorityFromCounts(in.Counts)
	if !ok {
		return ""
	}
	return s.formatOptionBadge(value, in.Options)
}

func (s Scoring) formatOptionBadge(value float64, options []Option) string {
	if formatOptionLabel(value, options) == "" {
		return ""
	}
	return "badge-subtle-secondary"
}

func (s Scoring) formatBooleanSummaryBadge(in Input) string {
	if in.Total == 0 {
		return ""
	}
	if countForValue(in.Counts, 1) > 0 {
		return s.formatBooleanBadge(1)
	}
	return s.formatBooleanBadge(0)
}

func (s Scoring) formatThreePointLikertSummaryBadge(in Input) string {
	value, _, ok := majorityFromCounts(in.Counts)
	if !ok {
		return ""
	}
	return s.formatThreePointLikertBadge(value)
}

func (s Scoring) formatFivePointLikertSummaryBadge(in Input) string {
	stored := clampFivePointLikert(in.RawAverage)
	return s.formatFivePointLikertBadge(math.Round(stored))
}

func (s Scoring) formatBooleanBadge(value float64) string {
	if value == 1 {
		return "badge-subtle-success"
	}
	return "badge-subtle-danger"
}

func (s Scoring) formatThreePointLikertBadge(value float64) string {
	if value == -1 {
		return "badge-subtle-danger"
	}
	if value == 0 {
		return "badge-subtle-secondary"
	}
	if value == 1 {
		return "badge-subtle-success"
	}
	return ""
}

func (s Scoring) formatFivePointLikertBadge(value float64) string {
	if value == -2 {
		return "badge-subtle-danger"
	}
	if value == -1 {
		return "badge-subtle-danger"
	}
	if value == 0 {
		return "badge-subtle-secondary"
	}
	if value == 1 {
		return "badge-subtle-success"
	}
	if value == 2 {
		return "badge-subtle-success"
	}
	return ""
}

func (s Scoring) formatNumericBadge(value float64) string {
	if value < 0.5 {
		return "badge-subtle-danger"
	}
	if value < 0.75 {
		return "badge-subtle-warning"
	}
	if 0.75 <= value && value <= 1.0 {
		return "badge-subtle-success"
	}
	return ""
}

func clampFivePointLikert(stored float64) float64 {
	if stored < -2 {
		return -2
	}
	if stored > 2 {
		return 2
	}
	return stored
}

func countForValue(counts map[string]int64, target float64) int64 {
	var count int64
	for key, occurrences := range counts {
		value, err := strconv.ParseFloat(key, 64)
		if err == nil && value == target {
			count += occurrences
		}
	}
	return count
}

// majorityFromCounts returns the score value with the highest count when the scores are for a metric with the
// boolean or 3-point Likert type. Ties prefer the higher score.
func majorityFromCounts(counts map[string]int64) (value float64, count int64, ok bool) {
	var highestCountValue float64
	var highestCount int64
	var highestCountFound bool

	for key, n := range counts {
		if n <= 0 {
			continue
		}
		v, err := strconv.ParseFloat(key, 64)
		if err != nil {
			continue
		}
		if !highestCountFound || n > highestCount || (n == highestCount && v > highestCountValue) {
			highestCountValue, highestCount, highestCountFound = v, n, true
		}
	}
	if !highestCountFound {
		return 0, 0, false
	}
	return highestCountValue, highestCount, true
}

package scoring

import (
	"fmt"
	"math"
	"strconv"
)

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

// Input holds values displayed in the evaluations table.
// FormatList uses Value. FormatSummary uses Total, RawAverage, and Counts.
// Count keys are stored score strings (e.g. "1", "-1").
type Input struct {
	Value      float64
	Total      int64
	RawAverage float64
	Counts     map[string]int64
}

// FormatScores formats a score for the list or experiment summary views so that they
// are easier for viewers to understand.
func (s Scoring) FormatScores(format Format, in Input) string {
	switch format {
	case FormatList:
		return s.formatListScore(in.Value)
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
		return s.formatListBadge(in.Value)
	case FormatSummary:
		return s.formatSummaryBadge(in)
	default:
		return ""
	}
}

func (s Scoring) formatListScore(value float64) string {
	switch s {
	case Boolean:
		return s.formatBoolean(value)
	case ThreePointLikert:
		return s.formatThreePointLikert(value)
	case FivePointLikert:
		return s.formatFivePointLikert(value)
	case Numeric:
		return s.formatNumeric(value)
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
	}
	return ""
}

func (s Scoring) formatBooleanSummary(in Input) string {
	value, count, ok := majorityFromCounts(in.Counts)
	if !ok || in.Total == 0 {
		return ""
	}
	label := s.formatBoolean(value)
	if label == "" {
		return ""
	}
	return fmt.Sprintf("%d/%d - %s", count, in.Total, label)
}

func (s Scoring) formatThreePointLikertSummary(in Input) string {
	value, _, ok := majorityFromCounts(in.Counts)
	if !ok {
		return ""
	}
	return s.formatThreePointLikert(value)
}

func (s Scoring) formatFivePointLikertSummary(in Input) string {
	stored := clampFivePointLikert(in.RawAverage)
	rounded := math.Round(stored)
	label := s.formatFivePointLikert(rounded)
	if label == "" {
		return ""
	}
	return fmt.Sprintf("%.1f - %s", normalizeFivePointLikertDisplay(stored), label)
}

// normalizeFivePointLikertDisplay maps stored averages (-2..2) to a 1-5 scale.
func normalizeFivePointLikertDisplay(stored float64) float64 {
	return clampFivePointLikert(stored) + 3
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

func (s Scoring) formatListBadge(value float64) string {
	switch s {
	case Boolean:
		return s.formatBooleanBadge(value)
	case ThreePointLikert:
		return s.formatThreePointLikertBadge(value)
	case FivePointLikert:
		return s.formatFivePointLikertBadge(value)
	case Numeric:
		return s.formatNumericBadge(value)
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
	}
	return ""
}

func (s Scoring) formatBooleanSummaryBadge(in Input) string {
	value, _, ok := majorityFromCounts(in.Counts)
	if !ok {
		return ""
	}
	return s.formatBooleanBadge(value)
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

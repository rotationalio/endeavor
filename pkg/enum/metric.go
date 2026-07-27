package enum

import (
	"fmt"
	"math"
	"strconv"
)

// NOTE:Enumify’s generated tests are turned off here because the enum uses
// non-contiguous values with blank spaces and custom terminators.
//go:generate enumify -names metricTypeNames -no-tests

// Deprecated: Use evaluation.Scoring instead.
// TODO: remove this tyhpe when archivev1 is removed.
type MetricType uint8

// =============================================================================
// User-defined metrics
// =============================================================================
const (
	MetricTypeUnknown MetricType = iota
	MetricTypeBoolean
	MetricTypeThreePointLikert
	MetricTypeFivePointLikert
	MetricTypeCategorical
	MetricTypeNumeric
	MetricTypeRanking

	// Terminator for user defined metrics; normally not required for enumify enums
	// but due to quirks of MetricType it is required here.
	// NOTE: you should not reorder the enums, just append them to the list above
	// to add new values.
	metricTypeUserTerminator
)

// metricTypeUserSlugIcons holds user-defined metric type slugs and icons for enumify;
// newMetricTypeNames copies these into metricTypeNames starting at index 0.
//
// NOTE: keep the same order as the MetricType iota block above (excluding the terminator);
// append only.
var metricTypeUserSlugIcons = [][]string{
	// Slugs (same order as user-defined MetricType constants above)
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

// =============================================================================
// Computed metrics
// =============================================================================
const (
	MetricTypeComputed MetricType = iota + 64
	MetricTypeGradeLevel
	MetricTypeReadingEase
	MetricTypeWordTokenCount
	MetricPromptResponseCoherence

	// Terminator for computed metrics; normally not required for enumify enums
	// but due to quirks of MetricType it is required here.
	// NOTE: you should not reorder the enums, just append them to the list above
	// to add new values.
	metricTypeComputedTerminator
)

// metricTypeComputedSlugIcons holds computed metric type slugs and icons for enumify;
// newMetricTypeNames copies these into metricTypeNames starting at MetricTypeComputed.
//
// NOTE: keep the same order as the MetricType iota block above (excluding the terminator);
// append only.
var metricTypeComputedSlugIcons = [][]string{
	// Slugs (same order as computed MetricType constants above)
	{
		"computed",
		"grade-level",
		"reading-ease",
		"token-count",
		"pr-coherence",
	},
	// Font Awesome icon classes
	{
		"fas fa-fw fa-calculator",
		"fas fa-fw fa-graduation-cap",
		"fas fa-fw fa-book-open",
		"fas fa-fw fa-hashtag",
		"fas fa-fw fa-puzzle-piece",
	},
}

// =============================================================================
// MetricType Methods
// =============================================================================

// Icon returns the Font Awesome icon class for this metric type.
func (m MetricType) Icon() string {
	switch {
	case m < metricTypeUserTerminator:
		if int(m) < len(metricTypeNames[1]) {
			return metricTypeNames[1][m]
		}
	case m >= MetricTypeComputed && m < metricTypeComputedTerminator:
		if int(m) < len(metricTypeNames[1]) {
			return metricTypeNames[1][m]
		}
	}
	return metricTypeNames[1][MetricTypeUnknown]
}

// IsComputed reports whether m is a computed (system-derived) metric type.
func (m MetricType) IsComputed() bool {
	return m >= MetricTypeComputed && m < metricTypeComputedTerminator
}

//============================================================================
// MetricTypeNames
//============================================================================

// This runs a single time when the package loads (package-level var initialization,
// before any init function here); all goroutines read the same table. See
// https://go.dev/ref/spec#Package_initialization
var metricTypeNames = newMetricTypeNames()

// newMetricTypeNames builds the metricTypeNames table for enumify: two parallel rows
// (short names / slugs and Font Awesome icon classes), each index aligned with the
// numeric value of MetricType. Indexes 0–6 are user-defined types; 7–63 are left
// blank for reserved or unused values; 64 onward are computed types. The row length
// is metricTypeComputedTerminator+1 so every constant fits, including terminators.
func newMetricTypeNames() [][]string {
	// Calculate the total number of cells needed (including terminators) and
	// create the rows
	n := int(metricTypeComputedTerminator + 1)
	row0 := make([]string, n)
	row1 := make([]string, n)

	// Copy user-defined slugs and icons into row0 and row1 (starting at index 0)
	u0, u1 := metricTypeUserSlugIcons[0], metricTypeUserSlugIcons[1]
	copy(row0[:len(u0)], u0)
	copy(row1[:len(u1)], u1)

	// Copy computed slugs and icons into row0 and row1 (starting at index MetricTypeComputed)
	base := int(MetricTypeComputed)
	c0, c1 := metricTypeComputedSlugIcons[0], metricTypeComputedSlugIcons[1]
	copy(row0[base:base+len(c0)], c0)
	copy(row1[base:base+len(c1)], c1)

	return [][]string{row0, row1}
}

// ============================================================================
// Metric Score Formatting
// ============================================================================

// ScoreFormatMode determines which scores to display: list (per-reviewer) or summary (aggregated).
type ScoreFormatMode uint8

const (
	ScoreFormatList ScoreFormatMode = iota
	ScoreFormatSummary
)

// ScoreFormatInput holds values that will be displayed in the evaluations table. List mode uses Value. Summary mode uses
// Total, RawAverage, and Counts.
type ScoreFormatInput struct {
	Value      float64
	Total      int64
	RawAverage float64
	Counts     map[string]int64
}

// FormatScores formats a score for the list or experiment summary views so that they
// are easier for viewers to understand.
func (m MetricType) FormatScores(mode ScoreFormatMode, in ScoreFormatInput) string {
	switch mode {
	case ScoreFormatList:
		return m.formatListScore(in.Value)
	case ScoreFormatSummary:
		return m.formatSummaryScore(in)
	default:
		return ""
	}
}

// Badge returns the badge class used to style the scores in the evaluations table.
func (m MetricType) Badge(mode ScoreFormatMode, in ScoreFormatInput) string {
	switch mode {
	case ScoreFormatList:
		return m.formatListBadge(in.Value)
	case ScoreFormatSummary:
		return m.formatSummaryBadge(in)
	default:
		return ""
	}
}

func (m MetricType) formatListScore(value float64) string {
	switch m {
	case MetricTypeBoolean:
		return m.formatBoolean(value)
	case MetricTypeThreePointLikert:
		return m.formatThreePointLikert(value)
	case MetricTypeFivePointLikert:
		return m.formatFivePointLikert(value)
	case MetricTypeNumeric:
		return m.formatNumeric(value)
	}
	return ""
}

func (m MetricType) formatListBadge(value float64) string {
	switch m {
	case MetricTypeBoolean:
		return m.formatBooleanBadge(value)
	case MetricTypeThreePointLikert:
		return m.formatThreePointLikertBadge(value)
	case MetricTypeFivePointLikert:
		return m.formatFivePointLikertBadge(value)
	case MetricTypeNumeric:
		return m.formatNumericBadge(value)
	}
	return ""
}

func (m MetricType) formatSummaryScore(in ScoreFormatInput) string {
	switch m {
	case MetricTypeBoolean:
		return m.formatBooleanSummary(in)
	case MetricTypeThreePointLikert:
		return m.formatThreePointLikertSummary(in)
	case MetricTypeFivePointLikert:
		return m.formatFivePointLikertSummary(in)
	case MetricTypeNumeric:
		return m.formatNumeric(in.RawAverage)
	}
	return ""
}

func (m MetricType) formatSummaryBadge(in ScoreFormatInput) string {
	switch m {
	case MetricTypeBoolean:
		return m.formatBooleanSummaryBadge(in)
	case MetricTypeThreePointLikert:
		return m.formatThreePointLikertSummaryBadge(in)
	case MetricTypeFivePointLikert:
		return m.formatFivePointLikertSummaryBadge(in)
	case MetricTypeNumeric:
		return m.formatNumericBadge(in.RawAverage)
	}
	return ""
}

func (m MetricType) formatBooleanSummary(in ScoreFormatInput) string {
	value, count, ok := majorityFromCounts(in.Counts)
	if !ok || in.Total == 0 {
		return ""
	}
	label := m.formatBoolean(value)
	if label == "" {
		return ""
	}
	return fmt.Sprintf("%d/%d - %s", count, in.Total, label)
}

func (m MetricType) formatBooleanSummaryBadge(in ScoreFormatInput) string {
	value, _, ok := majorityFromCounts(in.Counts)
	if !ok {
		return ""
	}
	return m.formatBooleanBadge(value)
}

func (m MetricType) formatThreePointLikertSummary(in ScoreFormatInput) string {
	value, _, ok := majorityFromCounts(in.Counts)
	if !ok {
		return ""
	}
	return m.formatThreePointLikert(value)
}

func (m MetricType) formatThreePointLikertSummaryBadge(in ScoreFormatInput) string {
	value, _, ok := majorityFromCounts(in.Counts)
	if !ok {
		return ""
	}
	return m.formatThreePointLikertBadge(value)
}

func (m MetricType) formatFivePointLikertSummary(in ScoreFormatInput) string {
	stored := clampFivePointLikert(in.RawAverage)
	rounded := math.Round(stored)
	label := m.formatFivePointLikert(rounded)
	if label == "" {
		return ""
	}
	return fmt.Sprintf("%.1f - %s", normalizeFivePointLikertDisplay(stored), label)
}

func (m MetricType) formatFivePointLikertSummaryBadge(in ScoreFormatInput) string {
	stored := clampFivePointLikert(in.RawAverage)
	return m.formatFivePointLikertBadge(math.Round(stored))
}

// normalizeFivePointLikertDisplay maps stored averages (-2..2) to a 1-5 scale.
func normalizeFivePointLikertDisplay(stored float64) float64 {
	return clampFivePointLikert(stored) + 3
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

func (m MetricType) FormatScore(s float64) string {
	return m.FormatScores(ScoreFormatList, ScoreFormatInput{Value: s})
}

func (m MetricType) ScoreBadge(s float64) string {
	return m.Badge(ScoreFormatList, ScoreFormatInput{Value: s})
}

func (m MetricType) formatBooleanBadge(s float64) string {
	if s == 1 {
		return "badge-subtle-success"
	}
	return "badge-subtle-danger"
}
func (m MetricType) formatBoolean(s float64) string {
	if s == 1 {
		return "Yes"
	}

	if s == 0 {
		return "No"
	}

	return ""
}

func (m MetricType) formatThreePointLikert(s float64) string {
	if s == -1 {
		return "Negative"
	}
	if s == 0 {
		return "Neutral"
	}
	if s == 1 {
		return "Positive"
	}
	return ""
}

func (m MetricType) formatThreePointLikertBadge(s float64) string {
	if s == -1 {
		return "badge-subtle-danger"
	}
	if s == 0 {
		return "badge-subtle-secondary"
	}
	if s == 1 {
		return "badge-subtle-success"
	}
	return ""
}

func (m MetricType) formatFivePointLikert(s float64) string {
	if s == -2 {
		return "Very Negative"
	}
	if s == -1 {
		return "Negative"
	}
	if s == 0 {
		return "Neutral"
	}
	if s == 1 {
		return "Positive"
	}
	if s == 2 {
		return "Very Positive"
	}
	return ""
}

func (m MetricType) formatFivePointLikertBadge(s float64) string {
	if s == -2 {
		return "badge-subtle-danger"
	}
	if s == -1 {
		return "badge-subtle-danger"
	}
	if s == 0 {
		return "badge-subtle-secondary"
	}
	if s == 1 {
		return "badge-subtle-success"
	}
	if s == 2 {
		return "badge-subtle-success"
	}
	return ""
}

func (m MetricType) formatNumeric(s float64) string {
	return fmt.Sprintf("%.2f%%", s*100)
}

func (m MetricType) formatNumericBadge(s float64) string {
	if s < 0.5 {
		return "badge-subtle-danger"
	}

	if s < 0.75 {
		return "badge-subtle-warning"
	}

	if 0.75 <= s && s <= 1.0 {
		return "badge-subtle-success"
	}

	return ""
}

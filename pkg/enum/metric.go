package enum

import "fmt"

// NOTE:Enumify’s generated tests are turned off here because the enum uses
// non-contiguous values with blank spaces and custom terminators.
//go:generate enumify -names metricTypeNames -no-tests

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
func (m MetricType) FormatScore(s float64) string {
	switch m {
	case MetricTypeBoolean:
		return m.formatBoolean(s)
	case MetricTypeThreePointLikert:
		return m.formatThreePointLikert(s)
	case MetricTypeFivePointLikert:
		return m.formatFivePointLikert(s)
	case MetricTypeNumeric:
		return m.formatNumeric(s)
	}
	return ""
}

func (m MetricType) ScoreBadge(s float64) string {
	switch m {
	case MetricTypeBoolean:
		return m.formatBooleanBadge(s)
	case MetricTypeThreePointLikert:
		return m.formatThreePointLikertBadge(s)
	case MetricTypeFivePointLikert:
		return m.formatFivePointLikertBadge(s)
	case MetricTypeNumeric:
		return m.formatNumericBadge(s)
	}
	return ""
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

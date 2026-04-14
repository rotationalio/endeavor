package enum

//go:generate enumify -names ContentTypeNames

// ContentType is the type of content that a comment is associated with, all content
// types specified need to have their own table in the database.
type ContentType uint8

const (
	ContentTypeUnknown ContentType = iota
	ContentTypeGeneration
	ContentTypeExperiment
)

var ContentTypeNames = []string{
	"unknown",
	"generation",
	"experiment",
}

//===========================================================================
// ContentType Pluralization
//===========================================================================

var ContentTypePlurals = []string{
	"unknown",
	"generations",
	"experiments",
}

func (d ContentType) Pluralize() string {
	if d >= ContentType(len(ContentTypePlurals)) {
		return ContentTypePlurals[0]
	}
	return ContentTypePlurals[d]
}

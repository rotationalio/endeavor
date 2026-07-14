package modality

import (
	"database/sql/driver"
	"fmt"
	"strconv"
	"strings"
)

// Modalities are bitmasks that allow us to specify multimodal types using a single
// type and binary operations. For example inputModality := Text | Image gives you a
// multimodal input modality of text and image.
//
// For future proofing purposes, we allow up to 16 different modalities using a uint16
// bitmask. Right now there are only 9 modalities, leaving room for an additional 7.
//
// In databases, store modalities as a SMALLINT (16 bits) for maximum space storage.
// This package handles the conversion to and from the int16 type used in database
// storage to the uint16 type used in the codebase.
type Modality uint16

type NullModality struct {
	Modality Modality
	Valid    bool
}

const (
	Text Modality = 1 << iota
	Image
	Audio
	Video
	Document
	Spatial
	TimeSeries
	Robotic
	Genomic
)

var modes = [9]Modality{
	Text,
	Image,
	Audio,
	Video,
	Document,
	Spatial,
	TimeSeries,
	Robotic,
	Genomic,
}

var names = [9]string{
	"Text",
	"Image",
	"Audio",
	"Video",
	"Document",
	"Spatial",
	"TimeSeries",
	"Robotic",
	"Genomic",
}

func (m Modality) String() string {
	if m == 0 {
		return "None"
	}

	sb := strings.Builder{}
	prev := false

	for i, mode := range modes {
		if m&mode != 0 {
			if prev {
				sb.WriteString(" | ")
			}
			sb.WriteString(names[i])
			prev = true
		}
	}

	s := sb.String()
	if s == "" {
		return "Unknown"
	}
	return s
}

func (m Modality) IsText() bool {
	return m&Text != 0
}

func (m Modality) IsImage() bool {
	return m&Image != 0
}

func (m Modality) IsAudio() bool {
	return m&Audio != 0
}

func (m Modality) IsVideo() bool {
	return m&Video != 0
}

func (m Modality) IsDocument() bool {
	return m&Document != 0
}

func (m Modality) IsSpatial() bool {
	return m&Spatial != 0
}

func (m Modality) IsTimeSeries() bool {
	return m&TimeSeries != 0
}

func (m Modality) IsRobotic() bool {
	return m&Robotic != 0
}

func (m Modality) IsGenomic() bool {
	return m&Genomic != 0
}

func (m Modality) IsZero() bool {
	return m == 0
}

// --- Conversion Helpers ---

func (m Modality) NullModality() NullModality {
	return NullModality{Modality: m, Valid: m > 0}
}

func (n NullModality) ToModality() (m Modality, ok bool) {
	return n.Modality, n.Valid
}

//============================================================================
// Database Methods
//============================================================================

// Scan implements [sql.Scanner] for database storage and expects an unsigned integer
// value. Use SMALLINT (16 bit integers) for database storage.
func (m *Modality) Scan(src any) (err error) {
	if src == nil {
		*m = 0
		return nil
	}

	// Database drivers can return integers in various types.
	switch v := src.(type) {
	case []byte:
		var i int
		if i, err = strconv.Atoi(string(v)); err != nil {
			return err
		}
		*m = Modality(i)
	case int16:
		*m = Modality(v)
	case int32:
		*m = Modality(v)
	case int64:
		*m = Modality(v)
	case uint16:
		*m = Modality(v)
	case uint32:
		*m = Modality(v)
	case uint64:
		*m = Modality(v)
	case int:
		*m = Modality(v)
	case uint:
		*m = Modality(v)
	default:
		return fmt.Errorf("cannot scan %T into Modality", src)
	}

	return nil
}

// Driver implements [driver.Valuer] for database storage and returns a signed integer
// value. Use SMALLINT (16 bit integers) for database storage.
func (m Modality) Value() (driver.Value, error) {
	return int64(m), nil
}

// Scan implements [sql.Scanner] for database storage and expects an unsigned integer
// value. Use SMALLINT (16 bit integers) for database storage. This struct is used to
// store nullable modalities in the database.
func (n *NullModality) Scan(src any) (err error) {
	if src == nil {
		n.Modality, n.Valid = 0, false
		return nil
	}

	if err = n.Modality.Scan(src); err != nil {
		return err
	}

	n.Valid = n.Modality > 0
	return nil
}

// Driver implements [driver.Valuer] for database storage and returns a signed integer
// value. Use SMALLINT (16 bit integers) for database storage. This struct is used to
// store nullable modalities in the database.
func (n NullModality) Value() (driver.Value, error) {
	if !n.Valid {
		return nil, nil
	}
	return n.Modality.Value()
}

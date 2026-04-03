package enum

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
)

// TODO: Use Honu MIME Types
type MimeType uint8

const (
	MimeTypeUnknown MimeType = iota
	MimeTypeTextPlain
	MimeTypeTextMarkdown
	MimeTypeTextHTML
	MimeTypeTextCSV
	MimeTypeTextYAML
	MimeTypeApplicationJSON
	MimeTypeApplicationXML
	MimeTypeApplicationPDF
	MimeTypeApplicationMSWord
	MimeTypeApplicationMSExcel
	MimeTypeAudioMP4
)

var MimeTypeStrings = map[string]MimeType{
	"unknown":                  MimeTypeUnknown,
	"text/plain":               MimeTypeTextPlain,
	"text/markdown":            MimeTypeTextMarkdown,
	"text/html":                MimeTypeTextHTML,
	"text/csv":                 MimeTypeTextCSV,
	"text/yaml":                MimeTypeTextYAML,
	"application/json":         MimeTypeApplicationJSON,
	"application/xml":          MimeTypeApplicationXML,
	"application/pdf":          MimeTypeApplicationPDF,
	"application/msword":       MimeTypeApplicationMSWord,
	"application/vnd.ms-excel": MimeTypeApplicationMSExcel,
	"audio/mp4":                MimeTypeAudioMP4,
}

func ParseMimeType(s any) (MimeType, error) {
	switch v := s.(type) {
	case string:
		s = strings.ToLower(v)
		if s == "" {
			return MimeTypeUnknown, nil
		}

		if mt, ok := MimeTypeStrings[v]; ok {
			return mt, nil
		}
		return MimeTypeUnknown, fmt.Errorf("invalid mime type: %q", s)
	case uint8:
		return MimeType(v), nil
	case MimeType:
		return v, nil
	default:
		return MimeTypeUnknown, fmt.Errorf("cannot parse %T to MimeType", s)
	}
}

func ParseFileExt(path string) MimeType {
	switch filepath.Ext(path) {
	case "txt":
		return MimeTypeTextPlain
	case "md":
		return MimeTypeTextMarkdown
	case "html", "htm":
		return MimeTypeTextHTML
	case "csv":
		return MimeTypeTextCSV
	case "yaml", "yml":
		return MimeTypeTextYAML
	case "json":
		return MimeTypeApplicationJSON
	case "xml":
		return MimeTypeApplicationXML
	case "pdf":
		return MimeTypeApplicationPDF
	case "doc", "docx":
		return MimeTypeApplicationMSWord
	case "xls", "xlsx":
		return MimeTypeApplicationMSExcel
	default:
		return MimeTypeUnknown
	}
}

func (m MimeType) String() string {
	switch m {
	case MimeTypeTextPlain:
		return "text/plain"
	case MimeTypeTextMarkdown:
		return "text/markdown"
	case MimeTypeTextHTML:
		return "text/html"
	case MimeTypeTextCSV:
		return "text/csv"
	case MimeTypeTextYAML:
		return "text/yaml"
	case MimeTypeApplicationJSON:
		return "application/json"
	case MimeTypeApplicationXML:
		return "application/xml"
	case MimeTypeApplicationPDF:
		return "application/pdf"
	case MimeTypeApplicationMSWord:
		return "application/msword"
	case MimeTypeApplicationMSExcel:
		return "application/vnd.ms-excel"
	default:
		return "unknown"
	}
}

//==================================================================
// JSON Serialization and Deserialization
//==================================================================

func (m MimeType) MarshalJSON() ([]byte, error) {
	return json.Marshal(m.String())
}

func (m *MimeType) UnmarshalJSON(data []byte) (err error) {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}

	if *m, err = ParseMimeType(s); err != nil {
		return err
	}
	return nil
}

func (m MimeType) MarshalYAML() (any, error) {
	return m.String(), nil
}

func (m *MimeType) UnmarshalYAML(unmarshal func(any) error) (err error) {
	var s string
	if err = unmarshal(&s); err != nil {
		return err
	}

	if *m, err = ParseMimeType(s); err != nil {
		return err
	}
	return nil
}

//==================================================================
// Database Interactions
//==================================================================

func (d *MimeType) Scan(src any) (err error) {
	switch x := src.(type) {
	case nil:
		return nil
	case string:
		*d, err = ParseMimeType(x)
		return err
	case []byte:
		*d, err = ParseMimeType(string(x))
		return err
	}

	return fmt.Errorf("cannot scan %T into MimeType", src)
}

func (d MimeType) Value() (driver.Value, error) {
	return d.String(), nil
}

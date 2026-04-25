package enum

import (
	"mime"
	"path/filepath"
)

// TODO: create specialized MIME package like the one in Honu.
// Tests are skipped: several MIME strings exceed enumify's default DB VARCHAR test limit (16).
//go:generate enumify -names mimeTypeNames -no-tests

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

var mimeTypeNames = []string{
	"unknown",
	"text/plain",
	"text/markdown",
	"text/html",
	"text/csv",
	"text/yaml",
	"application/json",
	"application/xml",
	"application/pdf",
	"application/msword",
	"application/vnd.ms-excel",
	"audio/mp4",
}

// ParseFileExt maps file extensions to MIME types.
func ParseFileExt(path string) MimeType {
	switch filepath.Ext(path) {
	case ".txt":
		return MimeTypeTextPlain
	case ".md":
		return MimeTypeTextMarkdown
	case ".html", ".htm":
		return MimeTypeTextHTML
	case ".csv":
		return MimeTypeTextCSV
	case ".yaml", ".yml":
		return MimeTypeTextYAML
	case ".json":
		return MimeTypeApplicationJSON
	case ".xml":
		return MimeTypeApplicationXML
	case ".pdf":
		return MimeTypeApplicationPDF
	case ".doc", ".docx":
		return MimeTypeApplicationMSWord
	case ".xls", ".xlsx":
		return MimeTypeApplicationMSExcel
	case ".mp4":
		return MimeTypeAudioMP4
	default:
		return MimeTypeUnknown
	}
}

func ParseMediaType(s string) (_ MimeType, err error) {
	var mediaType string
	if mediaType, _, err = mime.ParseMediaType(s); err != nil {
		return MimeTypeUnknown, err
	}
	return ParseMimeType(mediaType)
}

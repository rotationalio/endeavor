package media

import (
	"mime"
	"path/filepath"
)

// TODO: is this used anywhere in the code?
// TODO: create a more comprehensive map of extensions to media types.
// TODO: reverse media type to extension map.
var extensionMap = map[string]Type{
	".txt":  TextPlain,
	".md":   TextMarkdown,
	".html": TextHTML,
	".htm":  TextHTML,
	".csv":  TextCSV,
	".yml":  ApplicationYAML,
	".yaml": ApplicationYAML,
	".json": ApplicationJSON,
	".xml":  ApplicationXML,
	".pdf":  ApplicationPDF,
	".doc":  ApplicationMSWord,
	".docx": ApplicationMSWord,
	".xls":  ApplicationMSExcel,
	".xlsx": ApplicationMSExcel,
	".mp4":  AudioMP4,
}

func TypeByExtension(path string) Type {
	// Lookup Endeavor known file extensions.
	ext := filepath.Ext(path)
	if t, ok := extensionMap[ext]; ok {
		return t
	}

	// Use host operating system's MIME type database to determine the media type.
	if contentType := mime.TypeByExtension(ext); contentType != "" {
		return Type(contentType)
	}

	// Return unknown media type.
	return UnknownMediaType
}

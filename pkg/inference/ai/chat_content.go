package ai

// ContentPartKind identifies one segment of multimodal message content.
type ContentPartKind string

const (
	PartKindText       ContentPartKind = "text"
	PartKindImageURL   ContentPartKind = "image_url"
	PartKindInputAudio ContentPartKind = "input_audio"
	PartKindFile       ContentPartKind = "file"
	PartKindVideoURL   ContentPartKind = "video_url"
)

// ContentPart is a single segment of user or assistant content (text, image, audio, etc.).
// Only the fields relevant to Kind should be set.
type ContentPart struct {
	Kind  ContentPartKind
	Text  string
	Image *ImageContent
	Audio *AudioContent
	File  *FileContent
	Video *VideoContent
}

// ImageContent is vision input: a URL or data URL plus optional detail level.
type ImageContent struct {
	URL    string
	Detail string // e.g. auto, low, high; empty omits on the wire
}

// AudioContent is inline audio (base64) for chat-completions-shaped APIs.
type AudioContent struct {
	Data   string
	Format string
}

// FileContent is a document or generic file reference (URL, data URL, or opaque file id).
type FileContent struct {
	DataURL  string // e.g. data:application/pdf;base64,JVBERi0x...
	URL      string // e.g. https://example.com/document.pdf
	FileID   string
	Filename string
	MIMEType string
}

// VideoContent is video input referenced by URL.
type VideoContent struct {
	URL string
}

package horizon

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"

	"go.rtnl.ai/endeavor/pkg/horizon/media"
)

const DefaultKey = "context"

// Input is the raw input data that gets passed to a task to execute it. The input
// can come from a user and should supply the context information needed to render a
// prompt as well as any input attachments such as image references, files, videos,
// etc. that are returned from the task execution.
//
// TODO: this struct needs to be tested and validated.
type Input struct {
	// The source of the input (can be a user, but can also be previous tasks)
	Source string `json:"source,omitzero"`

	// The unique ID of the previous response to the model. Use this to
	// create multi-turn conversations
	PreviousResponseID string `json:"previous_response_id,omitzero"`

	// A system (or developer) message inserted into the model's context. When used
	// along with `previous_response_id`, the instructions from a previous response
	// will not be carried over to the next response. This makes it simple to swap out
	// system (or developer) messages in new responses.
	Instructions string `json:"instructions,omitzero"`

	// The context of the input that is used to render the prompt template.
	Context Context `json:"context,omitzero"`

	// Any attachments from a multipart request that are attached to the input.
	Attachments []*Attachment `json:"attachments,omitzero"`
}

// Load JSON data into the input context for prompt rendering. This will overwrite any
// existing context data that had been previously loaded.
func (i *Input) LoadJSON(m json.RawMessage) (err error) {
	i.Context = nil
	if err = json.Unmarshal(m, &i.Context); err != nil {
		return err
	}
	return nil
}

// Load a plain text string into the input context for prompt rendering. This will
// overwrite any existing context data that had been previously loaded.
func (i *Input) LoadText(s string) (err error) {
	i.Context = Context{DefaultKey: s}
	return nil
}

// Load a multipart-mime encoded message into the input context. If a JSON or plain
// text part is found, it will be loaded into the context using the LoadJSON or LoadText
// methods respectively. All other parts will be loaded as attachments.
// TODO: Chris - let's discuss this method.
func (i *Input) LoadMultipart(m *multipart.Reader) (err error) {
	// TODO: Handle forms more effectively here.
	var part *multipart.Part
	for part, err = m.NextPart(); err == nil; part, err = m.NextPart() {
		var mediaType media.MediaType
		if mediaType, err = media.Parse(part.Header.Get("Content-Type")); err != nil {
			return err
		}

		switch mediaType.Type {
		case media.ApplicationJSON:
			var data []byte
			if data, err = io.ReadAll(part); err != nil {
				return err
			}
			if err = i.LoadJSON(data); err != nil {
				return err
			}
		case media.TextPlain:
			var data []byte
			if data, err = io.ReadAll(part); err != nil {
				return err
			}
			if err = i.LoadText(string(data)); err != nil {
				return err
			}
		default:
			// TODO: Handle uploads by storing in the blobstore
			// TODO: ensure the URL is returned or a data URL is generated
			i.Attachments = append(i.Attachments, &Attachment{
				MimeType: mediaType.Type,
				Filename: part.FileName(),
			})
		}
	}

	if err == io.EOF {
		return nil
	}
	return err
}

//============================================================================
// Context Object
//============================================================================

// A context is a map of key-value pairs that are used to render a prompt template.
type Context map[string]any

// Returns true if the context is a single string value with the default key.
func (c Context) IsText() bool {
	if len(c) == 1 {
		if val, ok := c[DefaultKey]; ok {
			if _, ok := val.(string); ok {
				return true
			}
		}
	}
	return false
}

// Returns the string value if the context is a single string value with the default key.
// Otherwise returns the context as an indented JSON string.
func (c Context) String() (_ string, err error) {
	if c.IsText() {
		return c[DefaultKey].(string), nil
	}

	var data []byte
	if data, err = json.MarshalIndent(c, "", "  "); err != nil {
		return "", err
	}
	return string(data), nil
}

func (c Context) MarshalJSON() ([]byte, error) {
	if c.IsText() {
		return json.Marshal(c[DefaultKey])
	}
	return json.Marshal(map[string]any(c))
}

func (c *Context) UnmarshalJSON(data []byte) error {
	var v any
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}

	switch v := v.(type) {
	case string:
		*c = Context{DefaultKey: v}
	case map[string]any:
		*c = Context(v)
	default:
		return fmt.Errorf("cannot unmarshal %T into context", v)
	}

	return nil
}

func (c *Context) Scan(src interface{}) (err error) {
	switch v := src.(type) {
	case nil:
		return nil
	case []byte:
		return json.Unmarshal(v, &c)
	case string:
		return json.Unmarshal([]byte(v), &c)
	}

	return fmt.Errorf("cannot scan %T into context", src)
}

func (c Context) Value() (driver.Value, error) {
	return json.Marshal(c)
}

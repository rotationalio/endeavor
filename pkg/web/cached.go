package web

import (
	"bytes"
	"io"
	"net/http"
)

// CachedResponse is used to pre-render templates or to serialize JSON data into memory
// and implements the http.ResponseWriter interface so that the render.Render interface
// can be used to perform the actual caching. It also implements the io.Reader interface
// so that its underlying buffer can be read into a request body.
//
// For a template:
//
//	renderer := s.router.HTMLRender.Instance(name, data)
//	renderer.Render(cached)
//
// For JSON data:
//
//	renderer := render.JSON{Data: data}
//	renderer.Render(cached)
//
// Then to write the cached response into a gin.Context:
//
//	c.DataFromReader(http.StatusOK, cached.ContentLength(), cached.ContentType(), cached.Reader(), nil)
type CachedResponse struct {
	buffer        *bytes.Buffer
	data          []byte
	header        http.Header
	contentLength int64
}

var (
	_ http.ResponseWriter = (*CachedResponse)(nil)
	_ io.Writer           = (*CachedResponse)(nil)
)

// The renderer will set the content type onto the header of the response, which can
// be used to cache the content type and set on outgoing responses.
func (c *CachedResponse) Header() http.Header {
	if c.header == nil {
		c.header = make(http.Header, 1)
	}
	return c.header
}

// The template is rendered into the buffer using the io.Writer interface.
func (c *CachedResponse) Write(b []byte) (n int, err error) {
	// Initialize the cached template buffer if this is the first write or if a read
	// has been performed before this write.
	if c.buffer == nil {
		c.buffer = bytes.NewBuffer(make([]byte, 0, len(b)))
		c.data = nil
		c.contentLength = 0
	}

	n, err = c.buffer.Write(b)
	c.contentLength += int64(n)
	return n, err
}

// This is a no-op function that is unused but required to implement the http.ResponseWriter interface.
func (c *CachedResponse) WriteHeader(statusCode int) {
	panic("write header should never be called")
}

// The template is read from the buffer using the io.Reader interface.
func (c *CachedResponse) Reader() io.Reader {
	// When reader is called, the buffer is cleared and the data is set to allow
	// multiple current readers without additional allocations.
	if c.data == nil && c.contentLength > 0 {
		c.data = c.buffer.Bytes()
		c.buffer = nil
	}

	// Return a new reader for the cached data to allow multiple concurrent readers.
	return bytes.NewReader(c.data)
}

// The content length of the cached template.
func (c *CachedResponse) ContentLength() int64 {
	return c.contentLength
}

// The content type of the cached template.
func (c *CachedResponse) ContentType() string {
	return c.header.Get("Content-Type")
}

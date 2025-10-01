package markdown

import (
	"html/template"

	"github.com/gomarkdown/markdown"
	"github.com/gomarkdown/markdown/html"
	"github.com/gomarkdown/markdown/parser"
	"github.com/sym01/htmlsanitizer"
)

const (
	DefaultHTMLOpts = html.CommonFlags | html.HrefTargetBlank
)

func RenderHTMLWithDefaults(md string) (template.HTML, error) {
	return RenderHTML(md, parser.CommonExtensions, html.RendererOptions{Flags: DefaultHTMLOpts})
}

func RenderHTML(md string, extensions parser.Extensions, htmlOpts html.RendererOptions) (_ template.HTML, err error) {
	p := parser.NewWithExtensions(extensions)
	doc := p.Parse([]byte(md))
	renderer := html.NewRenderer(htmlOpts)

	var data []byte
	if data, err = htmlsanitizer.Sanitize(markdown.Render(doc, renderer)); err != nil {
		return "", err
	}
	return template.HTML(data), nil
}

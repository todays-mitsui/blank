package render

import (
	"bytes"
	"html"
	"strings"

	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	gmhtml "github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"

	"github.com/todays-mitsui/blank/internal/manuscript"
)

// markdown converts regions of a manuscript to HTML.
type markdown struct {
	md     goldmark.Markdown
	images *Images
	warn   func(string)
}

func newMarkdown(breaks bool, images *Images, warn func(string)) *markdown {
	m := &markdown{images: images, warn: warn}
	opts := []renderer.Option{
		gmhtml.WithUnsafe(),
		renderer.WithNodeRenderers(util.Prioritized(&imageRenderer{m: m}, 100)),
	}
	if breaks {
		opts = append(opts, gmhtml.WithHardWraps())
	}
	m.md = goldmark.New(
		goldmark.WithExtensions(
			extension.GFM,
			highlighting.NewHighlighting(
				highlighting.WithFormatOptions(chromahtml.WithClasses(true)),
			),
		),
		goldmark.WithParserOptions(
			parser.WithASTTransformers(util.Prioritized(linkTransformer{}, 900)),
		),
		goldmark.WithRendererOptions(opts...),
	)
	return m
}

// region converts the items of one region. imageOnly reports whether the
// region consists of images and nothing else.
func (m *markdown) region(items []manuscript.Item) (out string, imageOnly bool, err error) {
	src := []byte(toMarkdown(items))
	doc := m.md.Parser().Parse(text.NewReader(src))
	var buf bytes.Buffer
	if err := m.md.Renderer().Render(&buf, src, doc); err != nil {
		return "", false, err
	}
	return buf.String(), onlyImages(doc, src), nil
}

// onlyImages reports whether doc is one paragraph that holds only images
// (QR codes do not count).
func onlyImages(doc ast.Node, src []byte) bool {
	p := doc.FirstChild()
	if p == nil || p.NextSibling() != nil || p.Kind() != ast.KindParagraph {
		return false
	}
	n := 0
	for c := p.FirstChild(); c != nil; c = c.NextSibling() {
		switch v := c.(type) {
		case *ast.Image:
			if strings.EqualFold(nodeText(v, src), "qr") {
				return false
			}
			n++
		case *ast.Text:
			if strings.TrimSpace(string(v.Segment.Value(src))) != "" {
				return false
			}
		default:
			return false
		}
	}
	return n > 0
}

func nodeText(n ast.Node, src []byte) string {
	var b strings.Builder
	_ = ast.Walk(n, func(c ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch v := c.(type) {
		case *ast.Text:
			b.Write(v.Segment.Value(src))
		case *ast.String:
			b.Write(v.Value)
		}
		return ast.WalkContinue, nil
	})
	return b.String()
}

// linkTransformer makes links open in a new tab, so that the slides stay
// open during a talk.
type linkTransformer struct{}

func (linkTransformer) Transform(doc *ast.Document, _ text.Reader, _ parser.Context) {
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch v := n.(type) {
		case *ast.Link:
			if !bytes.HasPrefix(v.Destination, []byte("#")) {
				n.SetAttributeString("target", []byte("_blank"))
				n.SetAttributeString("rel", []byte("noopener"))
			}
		case *ast.AutoLink:
			n.SetAttributeString("target", []byte("_blank"))
			n.SetAttributeString("rel", []byte("noopener"))
		}
		return ast.WalkContinue, nil
	})
}

// imageRenderer renders images: it embeds or copies local files and turns
// ![qr](URL) into a QR code.
type imageRenderer struct {
	m *markdown
}

func (r *imageRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindImage, r.render)
}

func (r *imageRenderer) render(w util.BufWriter, src []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	n := node.(*ast.Image)
	alt := nodeText(n, src)
	dest := string(n.Destination)

	if strings.EqualFold(alt, "qr") {
		svg, err := qrSVG(dest)
		if err != nil {
			r.m.warn("cannot make a QR code for " + dest + ": " + err.Error())
			_, _ = w.WriteString(`<a href="` + html.EscapeString(dest) + `" target="_blank" rel="noopener">` + html.EscapeString(dest) + `</a>`)
			return ast.WalkSkipChildren, nil
		}
		_, _ = w.WriteString(`<a class="qr" href="` + html.EscapeString(dest) + `" target="_blank" rel="noopener">` +
			svg + `<span class="qr-url">` + html.EscapeString(dest) + `</span></a>`)
		return ast.WalkSkipChildren, nil
	}

	_, _ = w.WriteString(`<img src="` + html.EscapeString(r.m.images.Resolve(dest)) + `" alt="` + html.EscapeString(alt) + `"`)
	if len(n.Title) > 0 {
		_, _ = w.WriteString(` title="` + html.EscapeString(string(n.Title)) + `"`)
	}
	_, _ = w.WriteString(`>`)
	return ast.WalkSkipChildren, nil
}

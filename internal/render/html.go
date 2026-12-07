// Package render turns the pages of a manuscript into one HTML file.
package render

import (
	"bytes"
	_ "embed"
	"fmt"
	"html"
	"regexp"
	"strings"

	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/styles"

	"github.com/todays-mitsui/blank/internal/manuscript"
)

//go:embed assets/base.css
var baseCSS string

//go:embed assets/deck.js
var deckJS string

// DefaultStyle is the content of the style.css that blank generates.
//
//go:embed assets/style.css
var DefaultStyle string

// Options controls how a manuscript is rendered.
type Options struct {
	FrontMatter manuscript.FrontMatter
	// Style is the content of the CSS file that decides the look.
	Style  string
	Images *Images
	// Warn receives warnings that are not tied to a line.
	Warn func(string)
	// Meta is what the HTML tells other sites about itself; nil for none.
	Meta *Meta
	// Still renders the pages for a picture: nothing but the slide is shown.
	Still bool
}

// Meta describes the published slides to the sites that link to them.
type Meta struct {
	// URL is the address of the HTML.
	URL string
	// Image is the URL of the picture for og:image; empty for none.
	Image       string
	ImageWidth  int
	ImageHeight int
	// OEmbed is the URL of the oEmbed response (JSON); empty for none.
	OEmbed string
}

func (m *Meta) write(b *strings.Builder, title string) {
	esc := html.EscapeString
	fmt.Fprintf(b, "<link rel=\"canonical\" href=\"%s\">\n", esc(m.URL))
	b.WriteString("<meta property=\"og:type\" content=\"website\">\n")
	fmt.Fprintf(b, "<meta property=\"og:title\" content=\"%s\">\n", esc(title))
	fmt.Fprintf(b, "<meta property=\"og:url\" content=\"%s\">\n", esc(m.URL))
	if m.Image != "" {
		fmt.Fprintf(b, "<meta property=\"og:image\" content=\"%s\">\n", esc(m.Image))
		fmt.Fprintf(b, "<meta property=\"og:image:width\" content=\"%d\">\n", m.ImageWidth)
		fmt.Fprintf(b, "<meta property=\"og:image:height\" content=\"%d\">\n", m.ImageHeight)
		b.WriteString("<meta name=\"twitter:card\" content=\"summary_large_image\">\n")
	} else {
		b.WriteString("<meta name=\"twitter:card\" content=\"summary\">\n")
	}
	if m.OEmbed != "" {
		fmt.Fprintf(b, "<link rel=\"alternate\" type=\"application/json+oembed\" href=\"%s\" title=\"%s\">\n", esc(m.OEmbed), esc(title))
	}
}

// HTML renders pages as one HTML document.
func HTML(pages []manuscript.Page, opts Options) (string, error) {
	if opts.Warn == nil {
		opts.Warn = func(string) {}
	}
	if opts.Images == nil {
		opts.Images = &Images{}
	}
	if opts.Images.Warn == nil {
		opts.Images.Warn = opts.Warn
	}
	fm := opts.FrontMatter
	md := newMarkdown(fm.Breaks, opts.Images, opts.Warn)

	var slides strings.Builder
	n := 0
	for i := range pages {
		pg := &pages[i]
		if pg.Ignore {
			continue
		}
		n++
		s, err := slide(md, pg, n)
		if err != nil {
			return "", err
		}
		slides.WriteString(s)
	}

	width := 1080 * fm.AspectW / fm.AspectH

	var b strings.Builder
	b.WriteString("<!DOCTYPE html>\n")
	fmt.Fprintf(&b, "<html lang=\"%s\" data-mode=\"%s\">\n", html.EscapeString(fm.Lang), html.EscapeString(fm.Mode))
	b.WriteString("<head>\n<meta charset=\"utf-8\">\n")
	b.WriteString("<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n")
	b.WriteString("<meta name=\"generator\" content=\"blank\">\n")
	fmt.Fprintf(&b, "<title>%s</title>\n", html.EscapeString(fm.Title))
	if opts.Meta != nil {
		opts.Meta.write(&b, fm.Title)
	}
	justify := fm.Justify
	if justify == "" {
		justify = "center"
	}
	fmt.Fprintf(&b, "<style>\n:root { --slide-width: %dpx; --justify-content: %s; }\n@page { size: %dpx 1080px; margin: 0; }\n</style>\n", width, justify, width)
	fmt.Fprintf(&b, "<style>\n%s</style>\n", baseCSS)
	fmt.Fprintf(&b, "<style>\n%s</style>\n", highlightCSS())
	fmt.Fprintf(&b, "<style>\n%s</style>\n", closeSafe(opts.Style, "style"))
	if opts.Still {
		b.WriteString("<style>\n.page-number { display: none !important; }\n</style>\n")
	}
	b.WriteString("</head>\n<body>\n<main class=\"deck\">\n")
	b.WriteString(slides.String())
	b.WriteString("</main>\n<div class=\"page-number\"></div>\n")
	fmt.Fprintf(&b, "<script>\n%s</script>\n", deckJS)
	b.WriteString("</body>\n</html>\n")
	return b.String(), nil
}

// closeSafe keeps text embedded in a <style> element from closing it.
func closeSafe(s, tag string) string {
	if !strings.HasSuffix(s, "\n") {
		s += "\n"
	}
	return regexp.MustCompile(`(?i)</(`+tag+`)`).ReplaceAllString(s, `<\/$1`)
}

func hasText(items []manuscript.Item) bool {
	for _, it := range items {
		if it.Kind == manuscript.Text {
			return true
		}
	}
	return false
}

func slide(md *markdown, pg *manuscript.Page, number int) (string, error) {
	classes := []string{"slide"}
	var inner strings.Builder

	region := func(class string, items []manuscript.Item, wrap bool) error {
		out, imageOnly, err := md.region(items)
		if err != nil {
			return err
		}
		if imageOnly {
			class += " image-only"
		}
		if wrap {
			fmt.Fprintf(&inner, "<div class=\"%s\"><div class=\"slide-content\">\n%s</div></div>\n", class, out)
		} else {
			fmt.Fprintf(&inner, "<div class=\"%s\">\n%s</div>\n", class, out)
		}
		return nil
	}

	if pg.Title {
		classes = append(classes, "title")
	}

	if pg.HasColumns() {
		classes = append(classes, "columns")
		if len(pg.Header) > 0 {
			if err := region("slide-header", pg.Header, false); err != nil {
				return "", err
			}
		}
		tracks := make([]string, len(pg.Ratios))
		for i, r := range pg.Ratios {
			tracks[i] = fmt.Sprintf("minmax(0, %dfr)", r)
		}
		fmt.Fprintf(&inner, "<div class=\"slide-columns\" style=\"grid-template-columns: %s\">\n", strings.Join(tracks, " "))
		for _, col := range pg.Columns {
			if err := region("column", col, false); err != nil {
				return "", err
			}
		}
		inner.WriteString("</div>\n")
	} else {
		// The headings at the start of the page go to the top; the rest is the body.
		split := 0
		for split < len(pg.Body) && IsHeading(pg.Body[split]) {
			split++
		}
		header, body := pg.Body[:split], pg.Body[split:]
		switch {
		case len(header) > 0 && !hasText(body):
			classes = append(classes, "heading-only")
			if err := region("slide-header", pg.Body, false); err != nil {
				return "", err
			}
		case len(header) == 0 && !hasText(body):
			classes = append(classes, "empty")
		default:
			if len(header) > 0 {
				if err := region("slide-header", header, false); err != nil {
					return "", err
				}
			}
			if err := region("slide-body", body, true); err != nil {
				return "", err
			}
		}
	}

	var b strings.Builder
	fmt.Fprintf(&b, "<section class=\"%s\" id=\"%d\"", strings.Join(classes, " "), number)
	if pg.Skip {
		b.WriteString(" data-skip")
	}
	b.WriteString(">\n<div class=\"slide-inner\">\n")
	b.WriteString(inner.String())
	b.WriteString("</div>\n")
	if len(pg.Notes) > 0 {
		fmt.Fprintf(&b, "<aside class=\"note\" hidden>%s</aside>\n", html.EscapeString(strings.Join(pg.Notes, "\n")))
	}
	b.WriteString("</section>\n")
	return b.String(), nil
}

var classRe = regexp.MustCompile(`\.([A-Za-z_][A-Za-z0-9_-]*)`)

// highlightCSS returns the colors of syntax highlighting for both modes.
// Each theme is tied to its mode, so that a color one theme sets and the
// other does not cannot leak across. Selectors are wrapped in :where() so
// that style.css can override them.
func highlightCSS() string {
	var out strings.Builder
	for _, theme := range []struct{ name, prefix string }{
		{"github", `:where([data-mode="light"]) `},
		{"github-dark", `:where([data-mode="dark"]) `},
	} {
		var buf bytes.Buffer
		f := chromahtml.New(chromahtml.WithClasses(true))
		if err := f.WriteCSS(&buf, styles.Get(theme.name)); err != nil {
			continue
		}
		for _, line := range strings.Split(buf.String(), "\n") {
			open := strings.Index(line, "{")
			end := strings.Index(line, "*/")
			if open < 0 || end < 0 || end > open {
				continue
			}
			selector := strings.TrimSpace(line[end+2 : open])
			selector = classRe.ReplaceAllString(selector, ":where(.$1)")
			out.WriteString(theme.prefix + selector + " " + line[open:] + "\n")
		}
	}
	return out.String()
}

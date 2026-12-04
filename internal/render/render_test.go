package render

import (
	"strings"
	"testing"

	"github.com/todays-mitsui/blank/internal/manuscript"
)

func build(t *testing.T, src string) string {
	t.Helper()
	pages, _, err := manuscript.Pages(strings.Split(src, "\n"), 1)
	if err != nil {
		t.Fatalf("Pages: %v", err)
	}
	out, err := HTML(pages, Options{
		FrontMatter: manuscript.FrontMatter{Title: "t", AspectW: 16, AspectH: 9, Mode: "light", Justify: "center", Lang: "ja", Breaks: true},
		Style:       DefaultStyle,
		Images:      &Images{BaseDir: t.TempDir()},
	})
	if err != nil {
		t.Fatalf("HTML: %v", err)
	}
	i := strings.Index(out, "<main")
	j := strings.Index(out, "</main>")
	return out[i:j]
}

func mustContain(t *testing.T, out string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(out, w) {
			t.Errorf("output does not contain %q\n%s", w, out)
		}
	}
}

func mustNotContain(t *testing.T, out string, rejects ...string) {
	t.Helper()
	for _, r := range rejects {
		if strings.Contains(out, r) {
			t.Errorf("output contains %q\n%s", r, out)
		}
	}
}

func TestLayouts(t *testing.T) {
	out := build(t, "# only\n## headings\n\n# head\nbody\n\nbody only\n\n.\n\n<!-- title -->\n# cover\nname\n")
	mustContain(t, out,
		`<section class="slide heading-only" id="1">`,
		`<section class="slide" id="2">`,
		`<section class="slide" id="3">`,
		`<section class="slide empty" id="4">`,
		`<section class="slide title" id="5">`,
	)
}

func TestElementsEndWithoutBlankLines(t *testing.T) {
	out := build(t, "| a | b |\n|---|---|\n| c | d |\nafter table\n")
	mustContain(t, out, "</table>\n<p>after table</p>")

	out = build(t, "> q1\n> q2\nafter quote\n")
	mustContain(t, out, "</blockquote>\n<p>after quote</p>")

	out = build(t, "- one\n  more\n- two\nafter list\n")
	mustContain(t, out, "<li>one<br>\nmore</li>", "</ul>\n<p>after list</p>")
	mustNotContain(t, out, "<li><p>", "<li>\n<p>")
}

func TestElementsStartWithoutBlankLines(t *testing.T) {
	out := build(t, "steps\n2. two\n3. three\n")
	mustContain(t, out, "<p>steps</p>\n<ol start=\"2\">")

	out = build(t, "result\n| a | b |\n|---|---|\n| c | d |\n")
	mustContain(t, out, "<p>result</p>\n<table>")

	out = build(t, "text\n> quote\n")
	mustContain(t, out, "<p>text</p>\n<blockquote>")
}

func TestLineBreaksAndSpacer(t *testing.T) {
	out := build(t, "one\ntwo\n.\nthree\n")
	mustContain(t, out, "<p>one<br>\ntwo</p>\n<div class=\"spacer\"></div>\n<p>three</p>")
}

func TestEscapes(t *testing.T) {
	out := build(t, "\\.\n\\_\n\\---\n\\# not heading\n\\- not list\n1\\. not list\n")
	mustContain(t, out, "<p>.<br>\n_<br>\n---<br>\n# not heading<br>\n- not list<br>\n1. not list</p>")
}

func TestImageLines(t *testing.T) {
	out := build(t, "## fig\nhttps://example.com/a.png?w=800\n\\https://example.com/b.png\nhttps://example.com/page\n")
	mustContain(t, out,
		`<img src="https://example.com/a.png?w=800" alt="">`,
		`<a href="https://example.com/b.png" target="_blank" rel="noopener">https://example.com/b.png</a>`,
		`<a href="https://example.com/page" target="_blank" rel="noopener">`,
	)
	mustNotContain(t, out, `src="https://example.com/b.png"`)
}

func TestImageOnlyRegion(t *testing.T) {
	out := build(t, "## fig\nhttps://example.com/a.png\n")
	mustContain(t, out, `<div class="slide-body image-only">`)
}

func TestQRCode(t *testing.T) {
	out := build(t, "![qr](https://example.com/slides)\n")
	mustContain(t, out,
		`<a class="qr" href="https://example.com/slides"`,
		`<svg class="qr-code"`,
		`<span class="qr-url">https://example.com/slides</span>`,
	)
}

func TestColumnsAndSettings(t *testing.T) {
	out := build(t, "<!-- skip -->\n## h\n<!-- 3 | 2 -->\nleft\n\n.\n\n<!-- ignore -->\ngone\n\nlast\n<!-- memo -->\n")
	mustContain(t, out,
		`<section class="slide columns" id="1" data-skip>`,
		`grid-template-columns: minmax(0, 3fr) minmax(0, 2fr)`,
		`<section class="slide" id="2">`,
		`<aside class="note" hidden>memo</aside>`,
	)
	mustNotContain(t, out, "gone", `id="3"`)
}

func TestCodeIsHighlighted(t *testing.T) {
	out := build(t, "```go\nfunc main() {\n\n}\n```\nafter\n")
	mustContain(t, out, `<pre class="chroma">`, `<span class="kd">func</span>`, "<p>after</p>")
}

package manuscript

import (
	"strings"
	"testing"
)

func pages(t *testing.T, src string) ([]Page, []Warning) {
	t.Helper()
	ps, ws, err := Pages(strings.Split(src, "\n"), 1)
	if err != nil {
		t.Fatalf("Pages: %v", err)
	}
	return ps, ws
}

func texts(items []Item) string {
	var out []string
	for _, it := range items {
		if it.Kind == Spacer {
			out = append(out, "<spacer>")
		} else {
			out = append(out, it.Text)
		}
	}
	return strings.Join(out, "|")
}

func TestSeparators(t *testing.T) {
	blank := "page 1\n\n<!-- 1 | 1 -->\n\nleft\n\nright\n\npage 3\n"
	ruled := "page 1\n\n---\n\n<!-- 1 | 1 -->\n\nleft\n\nright\n\n---\n\npage 3\n"
	for _, src := range []string{blank, ruled} {
		ps, _ := pages(t, src)
		if len(ps) != 3 {
			t.Fatalf("got %d pages, want 3", len(ps))
		}
		if got := texts(ps[0].Body); got != "page 1" {
			t.Errorf("page 1 = %q", got)
		}
		if len(ps[1].Columns) != 2 || texts(ps[1].Columns[0]) != "left" || texts(ps[1].Columns[1]) != "right" {
			t.Errorf("page 2 columns = %v", ps[1].Columns)
		}
		if got := texts(ps[2].Body); got != "page 3" {
			t.Errorf("page 3 = %q", got)
		}
	}
}

func TestColumnsRightAfterDirective(t *testing.T) {
	ps, _ := pages(t, "## head\n<!-- 3 | 2 -->\nleft\n- a\n\nright\n\n## next\n")
	if len(ps) != 2 {
		t.Fatalf("got %d pages, want 2", len(ps))
	}
	p := ps[0]
	if texts(p.Header) != "## head" || texts(p.Columns[0]) != "left|- a" || texts(p.Columns[1]) != "right" {
		t.Errorf("header=%q columns=%v", texts(p.Header), p.Columns)
	}
	if p.Ratios[0] != 3 || p.Ratios[1] != 2 {
		t.Errorf("ratios = %v", p.Ratios)
	}
}

func TestMissingColumnsWarn(t *testing.T) {
	ps, ws := pages(t, "<!-- 1 | 1 | 1 -->\na\n")
	if len(ps) != 1 || len(ps[0].Columns) != 3 {
		t.Fatalf("pages = %+v", ps)
	}
	if len(ws) != 1 {
		t.Errorf("warnings = %v", ws)
	}
}

func TestColumnErrors(t *testing.T) {
	for name, src := range map[string]string{
		"two directives": "<!-- 1 | 1 -->\n<!-- 1 | 1 -->\n",
		"nested":         "<!-- 1 | 1 -->\na\n\n<!-- 1 | 1 -->\nb\n",
		"zero":           "<!-- 1 | 0 -->\na\n\nb\n",
		"open fence":     "```go\ncode\n",
		"open comment":   "<!-- note\ntext\n",
		"bad json":       "<!-- {\"skip\": } -->\na\n",
	} {
		if _, _, err := Pages(strings.Split(src, "\n"), 1); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestSpacersAndEmptyPage(t *testing.T) {
	ps, _ := pages(t, "a\n.\nb\n\n.\n\n_\nc\n..\n")
	if len(ps) != 3 {
		t.Fatalf("got %d pages, want 3", len(ps))
	}
	if got := texts(ps[0].Body); got != "a|<spacer>|b" {
		t.Errorf("page 1 = %q", got)
	}
	if got := texts(ps[1].Body); got != "<spacer>" {
		t.Errorf("page 2 = %q", got)
	}
	if got := texts(ps[2].Body); got != "<spacer>|c|.." {
		t.Errorf("page 3 = %q", got)
	}
}

func TestFenceKeepsBlankLines(t *testing.T) {
	ps, _ := pages(t, "## code\n```sh\necho a \\\n\n---\n.\n```\n\nnext\n")
	if len(ps) != 2 {
		t.Fatalf("got %d pages, want 2", len(ps))
	}
	if got := texts(ps[0].Body); got != "## code|```sh|echo a \\||---|.|```" {
		t.Errorf("page 1 = %q", got)
	}
}

func TestJoinLines(t *testing.T) {
	ps, _ := pages(t, "long \\\nline\nthis\n\\\nthat\nend\\\\\nkeep\\\n\nsame page\n")
	if len(ps) != 1 {
		t.Fatalf("got %d pages, want 1", len(ps))
	}
	if got := texts(ps[0].Body); got != `long line|this|that|end\\|keep|same page` {
		t.Errorf("body = %q", got)
	}
}

func TestPageSettingsAndNotes(t *testing.T) {
	src := strings.Join([]string{
		"<!-- title -->",
		"",
		"# Title",
		"<!-- a note -->",
		"",
		"<!-- skip:true -->",
		"## A",
		"<!-- {\"skip\": false, \"ignore\": true} -->",
		"",
		"## B",
		"<!-- skip: not a setting -->",
		"<!--",
		"two",
		"",
		"lines",
		"-->",
		"",
		"<!-- last note -->",
		"",
	}, "\n")
	ps, _ := pages(t, src)
	if len(ps) != 3 {
		t.Fatalf("got %d pages, want 3", len(ps))
	}
	if !ps[0].Title || len(ps[0].Notes) != 1 || ps[0].Notes[0] != "a note" {
		t.Errorf("page 1 = %+v", ps[0])
	}
	if ps[1].Skip || !ps[1].Ignore {
		t.Errorf("page 2 = %+v", ps[1])
	}
	want := []string{"skip: not a setting", "two\n\nlines", "last note"}
	if strings.Join(ps[2].Notes, ";") != strings.Join(want, ";") {
		t.Errorf("page 3 notes = %q", ps[2].Notes)
	}
	if got := texts(ps[2].Body); got != "## B" {
		t.Errorf("page 3 body = %q", got)
	}
}

func TestCommentWithTrailingTextIsMarkdown(t *testing.T) {
	ps, _ := pages(t, "<!-- x --> text\n")
	if got := texts(ps[0].Body); got != "<!-- x --> text" {
		t.Errorf("body = %q", got)
	}
}

func TestFrontMatterDefaultsAndFill(t *testing.T) {
	d, err := Read([]byte("# Hello\r\n\r\nbody\r\n"), "article")
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Missing) != 6 || d.BodyLine != 1 || d.FrontMatter.Title != "article" {
		t.Fatalf("doc = %+v", d)
	}
	want := "---\r\ntitle: article\r\naspect-ratio: 16:9\r\nmode: light\r\njustify-content: center\r\nlang: ja\r\nbreaks: true\r\n---\r\n\r\n# Hello\r\n\r\nbody\r\n"
	if got := string(d.Fill()); got != want {
		t.Errorf("Fill =\n%q\nwant\n%q", got, want)
	}
	d2, err := Read(d.Fill(), "article")
	if err != nil {
		t.Fatal(err)
	}
	if len(d2.Missing) != 0 || d2.BodyLine != 9 {
		t.Errorf("after fill: missing=%v bodyLine=%d", d2.Missing, d2.BodyLine)
	}
}

func TestFrontMatterPartial(t *testing.T) {
	src := "---\n# comment\nmode: dark\nauthor: me\naspect-ratio: 4:3\nbreaks:\n---\nbody\n"
	d, err := Read([]byte(src), "talk")
	if err != nil {
		t.Fatal(err)
	}
	fm := d.FrontMatter
	if fm.Mode != "dark" || fm.AspectW != 4 || fm.AspectH != 3 || !fm.Breaks || fm.Title != "talk" {
		t.Errorf("front matter = %+v", fm)
	}
	if strings.Join(d.Missing, ",") != "title,justify-content,lang" {
		t.Errorf("missing = %v", d.Missing)
	}
	if len(d.Warnings) != 1 || d.Warnings[0].Line != 4 {
		t.Errorf("warnings = %+v", d.Warnings)
	}
	want := "---\n# comment\nmode: dark\nauthor: me\naspect-ratio: 4:3\nbreaks:\ntitle: talk\njustify-content: center\nlang: ja\n---\nbody\n"
	if got := string(d.Fill()); got != want {
		t.Errorf("Fill =\n%s\nwant\n%s", got, want)
	}
}

func TestFrontMatterErrors(t *testing.T) {
	for name, src := range map[string]string{
		"unclosed": "---\ntitle: a\n",
		"bad yaml": "---\ntitle: [a\n---\n",
		"bad mode": "---\nmode: blue\n---\n",
		"bad ar":   "---\naspect-ratio: wide\n---\n",
		"bad jc":   "---\njustify-content: middle\n---\n",
	} {
		if _, err := Read([]byte(src), "a"); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

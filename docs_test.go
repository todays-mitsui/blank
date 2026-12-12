package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

// shape lists the lines that give a grammar file its structure: headings,
// code fences and table delimiter rows, with their line numbers.
func shape(doc string) []string {
	re := regexp.MustCompile("^(#{1,6} |`{3,}|\\|---)")
	var out []string
	for i, l := range strings.Split(doc, "\n") {
		if m := re.FindString(l); m != "" {
			out = append(out, fmt.Sprintf("%s@%d", strings.TrimSpace(m), i+1))
		}
	}
	return out
}

// The two grammar files are translations of each other: they must keep the
// same headings, code blocks and tables in the same places.
func TestGrammarFilesHaveTheSameShape(t *testing.T) {
	ja, en := shape(grammarJA), shape(grammarEN)
	if len(ja) != len(en) {
		t.Fatalf("grammar.ja.md has %d structural lines, grammar.en.md has %d", len(ja), len(en))
	}
	for i := range ja {
		if ja[i] != en[i] {
			t.Fatalf("structural line %d differs: ja %q, en %q", i, ja[i], en[i])
		}
	}
}

func TestGrammarFlag(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want string
		code int
	}{
		{[]string{"--grammar"}, grammarEN, 0},
		{[]string{"--grammar", "en"}, grammarEN, 0},
		{[]string{"--grammar", "ja"}, grammarJA, 0},
		{[]string{"--grammar=ja"}, grammarJA, 0},
		{[]string{"--grammar", "article.md"}, grammarEN, 0},
		{[]string{"--grammar=fr"}, "", 2},
	} {
		var out, errOut bytes.Buffer
		code := run(tc.args, &out, &errOut)
		if code != tc.code || out.String() != tc.want {
			t.Errorf("%v: code %d, %d bytes of output", tc.args, code, out.Len())
		}
	}
}

func TestUsageErrors(t *testing.T) {
	for _, args := range [][]string{
		{},
		{"-o", "-", "a.md", "b.md"},
		{"a.md", "-"},
		{"x/a.md", "y/a.md", "-o", "dist"},
		{"-"},
		{"--nope", "a.md"},
		{"-o", "-", "--watch", "a.md"},
		{"-o", "-", "--open", "a.md"},
		{"-o", "-", "--image-dir", "img", "a.md"},
		{"--style"},
		{"--url"},
		{"--url", "example.com/a.html", "a.md"},
		{"--url", "/slides/a.html", "a.md"},
		{"--url", "https://example.com/a.html#3", "a.md"},
		{"--url", "https://example.com/a.html", "-o", "-", "a.md"},
	} {
		var out, errOut bytes.Buffer
		if code := run(args, &out, &errOut); code != 2 {
			t.Errorf("%v: code %d, want 2", args, code)
		}
	}
}

func TestCompile(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "article.md")
	src := "---\ntitle: \"My Talk: Part 1\"\nmode: dark\n---\n\n# Hello\n\n## Page\n- a\n"
	if err := os.WriteFile(in, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := run([]string{in}, &out, &errOut); code != 0 {
		t.Fatalf("code %d: %s", code, errOut.String())
	}

	html, err := os.ReadFile(filepath.Join(dir, "article.html"))
	if err != nil {
		t.Fatalf("output: %v", err)
	}
	for _, want := range []string{`data-mode="dark"`, "<title>My Talk: Part 1</title>", `id="2"`, "--slide-width: 1920px", "--justify-content: center"} {
		if !strings.Contains(string(html), want) {
			t.Errorf("output does not contain %q", want)
		}
	}

	// The missing keys were added to the manuscript; nothing else changed.
	got, _ := os.ReadFile(in)
	want := "---\ntitle: \"My Talk: Part 1\"\nmode: dark\naspect-ratio: 16:9\njustify-content: center\nlang: ja\nbreaks: true\n---\n\n# Hello\n\n## Page\n- a\n"
	if string(got) != want {
		t.Errorf("manuscript =\n%s\nwant\n%s", got, want)
	}

	// style.css was generated and is not overwritten by a second run.
	style := filepath.Join(dir, "style.css")
	if _, err := os.Stat(style); err != nil {
		t.Fatalf("style.css: %v", err)
	}
	if err := os.WriteFile(style, []byte("em { color: red; }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	errOut.Reset()
	if code := run([]string{in}, &out, &errOut); code != 0 {
		t.Fatalf("second run: code %d: %s", code, errOut.String())
	}
	if strings.Contains(errOut.String(), "generated") || strings.Contains(errOut.String(), "added") {
		t.Errorf("second run wrote again: %s", errOut.String())
	}
	html, _ = os.ReadFile(filepath.Join(dir, "article.html"))
	if !strings.Contains(string(html), "em { color: red; }") {
		t.Errorf("output does not use the edited style.css")
	}

	// A CSS file named after the manuscript comes before style.css.
	if err := os.WriteFile(filepath.Join(dir, "article.css"), []byte("em { color: blue; }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code := run([]string{in}, &out, &errOut); code != 0 {
		t.Fatalf("third run: code %d: %s", code, errOut.String())
	}
	html, _ = os.ReadFile(filepath.Join(dir, "article.html"))
	if !strings.Contains(string(html), "em { color: blue; }") || strings.Contains(string(html), "em { color: red; }") {
		t.Errorf("output does not use article.css in place of style.css")
	}

	// --style comes before both.
	other := filepath.Join(dir, "other.css")
	if err := os.WriteFile(other, []byte("em { color: green; }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code := run([]string{"--style", other, in}, &out, &errOut); code != 0 {
		t.Fatalf("fourth run: code %d: %s", code, errOut.String())
	}
	html, _ = os.ReadFile(filepath.Join(dir, "article.html"))
	if !strings.Contains(string(html), "em { color: green; }") || strings.Contains(string(html), "em { color: blue; }") {
		t.Errorf("output does not use the file given with --style")
	}
}

// With a CSS file named after the manuscript, style.css is not generated.
func TestCompileWithOwnStyle(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "article.md")
	if err := os.WriteFile(in, []byte("# Hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "article.css"), []byte("em { color: blue; }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := run([]string{in}, &out, &errOut); code != 0 {
		t.Fatalf("code %d: %s", code, errOut.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "style.css")); !os.IsNotExist(err) {
		t.Errorf("style.css was generated: %v", err)
	}
	html, _ := os.ReadFile(filepath.Join(dir, "article.html"))
	if !strings.Contains(string(html), "em { color: blue; }") {
		t.Errorf("output does not use article.css")
	}
}

func TestCompileErrorHasLine(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "a.md")
	src := "---\ntitle: a\naspect-ratio: 16:9\nmode: light\njustify-content: end\nlang: ja\nbreaks: true\n---\n\npage\n\n```go\nopen\n"
	if err := os.WriteFile(in, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := run([]string{in}, &out, &errOut); code != 1 {
		t.Fatalf("code %d, want 1", code)
	}
	if !strings.Contains(errOut.String(), "a.md:12: code fence is not closed") {
		t.Errorf("stderr = %q", errOut.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "a.html")); err == nil {
		t.Errorf("output was written despite the error")
	}
}

func TestImages(t *testing.T) {
	dir := t.TempDir()
	png := []byte("\x89PNG\r\n\x1a\nfake")
	if err := os.MkdirAll(filepath.Join(dir, "img"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "img", "a.png"), png, 0o644); err != nil {
		t.Fatal(err)
	}
	in := filepath.Join(dir, "a.md")
	src := "---\ntitle: a\naspect-ratio: 16:9\nmode: light\njustify-content: center\nlang: ja\nbreaks: true\n---\n./img/a.png\n\n![x](missing.png)\n"
	if err := os.WriteFile(in, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}

	var out, errOut bytes.Buffer
	if code := run([]string{in}, &out, &errOut); code != 0 {
		t.Fatalf("code %d: %s", code, errOut.String())
	}
	html, _ := os.ReadFile(filepath.Join(dir, "a.html"))
	if !strings.Contains(string(html), `src="data:image/png;base64,`) {
		t.Errorf("image is not embedded")
	}
	if !strings.Contains(errOut.String(), "warning: image not found: missing.png") {
		t.Errorf("stderr = %q", errOut.String())
	}

	errOut.Reset()
	if code := run([]string{"--image-dir", "assets", "-o", filepath.Join(dir, "out") + "/", in}, &out, &errOut); code != 0 {
		t.Fatalf("code %d: %s", code, errOut.String())
	}
	html, _ = os.ReadFile(filepath.Join(dir, "out", "a.html"))
	if !strings.Contains(string(html), `src="assets/a.png"`) {
		t.Errorf("image is not referenced from the image directory")
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "out", "assets", "a.png")); !bytes.Equal(got, png) {
		t.Errorf("image was not copied")
	}
}

func TestCompileSeveral(t *testing.T) {
	dir := t.TempDir()
	fm := "---\ntitle: a\naspect-ratio: 16:9\nmode: light\njustify-content: center\nlang: ja\nbreaks: true\n---\n\n"
	for name, body := range map[string]string{"a.md": "# A\n", "b.md": "# B\n", "bad.md": "page\n\n```go\nopen\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(fm+body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	a, b := filepath.Join(dir, "a.md"), filepath.Join(dir, "b.md")

	// Each manuscript gets its own HTML; a path given twice is compiled once.
	var out, errOut bytes.Buffer
	if code := run([]string{a, b, a}, &out, &errOut); code != 0 {
		t.Fatalf("code %d: %s", code, errOut.String())
	}
	if n := strings.Count(errOut.String(), "wrote "); n != 2 {
		t.Errorf("wrote %d files, want 2: %s", n, errOut.String())
	}
	for _, name := range []string{"a.html", "b.html"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("output: %v", err)
		}
	}

	// A pattern the shell did not expand is expanded; an error in one
	// manuscript does not stop the others; the output is a directory.
	dist := filepath.Join(dir, "dist")
	errOut.Reset()
	if code := run([]string{"-o", dist, filepath.Join(dir, "*.md")}, &out, &errOut); code != 1 {
		t.Fatalf("code %d, want 1: %s", code, errOut.String())
	}
	if !strings.Contains(errOut.String(), "bad.md:12: code fence is not closed") {
		t.Errorf("stderr = %q", errOut.String())
	}
	for _, name := range []string{"a.html", "b.html"} {
		if _, err := os.Stat(filepath.Join(dist, name)); err != nil {
			t.Errorf("output: %v", err)
		}
	}
	if _, err := os.Stat(filepath.Join(dist, "bad.html")); err == nil {
		t.Errorf("output was written despite the error")
	}

	// With several inputs the output cannot be a file.
	if code := run([]string{"-o", filepath.Join(dir, "a.html"), a, b}, &out, &errOut); code != 2 {
		t.Errorf("code %d, want 2", code)
	}
}

const fullFrontMatter = "---\ntitle: \"A & B\"\naspect-ratio: 4:3\nmode: light\njustify-content: center\nlang: ja\nbreaks: true\n---\n\n"

// Without a browser the metadata is still written; only og:image is left out.
// A URL that ends with "/" is the directory of the HTML.
func TestURLWithoutBrowser(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CHROME_PATH", filepath.Join(dir, "no-such-browser"))
	in := filepath.Join(dir, "a.md")
	if err := os.WriteFile(in, []byte(fullFrontMatter+"# A\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := run([]string{"--url", "https://example.com/talk/", "-o", filepath.Join(dir, "index.html"), in}, &out, &errOut); code != 0 {
		t.Fatalf("code %d: %s", code, errOut.String())
	}
	if !strings.Contains(errOut.String(), "warning: cannot take the picture for og:image") {
		t.Errorf("stderr = %q", errOut.String())
	}
	html, _ := os.ReadFile(filepath.Join(dir, "index.html"))
	for _, want := range []string{
		`<link rel="canonical" href="https://example.com/talk/index.html">`,
		`<meta property="og:title" content="A &amp; B">`,
		`<meta property="og:url" content="https://example.com/talk/index.html">`,
		`<meta name="twitter:card" content="summary">`,
		`<link rel="alternate" type="application/json+oembed" href="https://example.com/talk/index.oembed.json" title="A &amp; B">`,
	} {
		if !strings.Contains(string(html), want) {
			t.Errorf("output does not contain %q", want)
		}
	}
	if strings.Contains(string(html), "og:image") {
		t.Errorf("output has og:image without a picture")
	}
	oembed, err := os.ReadFile(filepath.Join(dir, "index.oembed.json"))
	if err != nil {
		t.Fatalf("oEmbed: %v", err)
	}
	for _, want := range []string{`"title": "A & B"`, `"width": 640`, `"height": 480`, `src=\"https://example.com/talk/index.html\"`} {
		if !strings.Contains(string(oembed), want) {
			t.Errorf("oEmbed does not contain %q\n%s", want, oembed)
		}
	}
	if strings.Contains(string(oembed), "thumbnail") {
		t.Errorf("oEmbed has a thumbnail without a picture")
	}
	if left, _ := filepath.Glob(filepath.Join(dir, ".blank-og-*")); len(left) > 0 {
		t.Errorf("temporary files are left: %v", left)
	}
}

// fakeBrowser writes a script that stands in for the browser: it saves the
// page it is shown and writes a file where the picture is asked for.
func fakeBrowser(t *testing.T, dir string) (shown string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in for the browser is a shell script")
	}
	shown = filepath.Join(dir, "shown.html")
	script := "#!/bin/sh\nfor a in \"$@\"; do\n  case \"$a\" in\n    --screenshot=*) printf 'PNG' > \"${a#--screenshot=}\" ;;\n    file://*) cp \"${a#file://}\" '" + shown + "' ;;\n  esac\ndone\n"
	path := filepath.Join(dir, "browser.sh")
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CHROME_PATH", path)
	return shown
}

func TestURLPicture(t *testing.T) {
	dir := t.TempDir()
	shown := fakeBrowser(t, dir)
	in := filepath.Join(dir, "a.md")
	if err := os.WriteFile(in, []byte(fullFrontMatter+"# First\n\n<!-- title -->\n# Cover\n\n# Last\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := run([]string{"--url", "https://example.com/talks/a.html?v=1", in}, &out, &errOut); code != 0 {
		t.Fatalf("code %d: %s", code, errOut.String())
	}
	if strings.Contains(errOut.String(), "warning") {
		t.Errorf("stderr = %q", errOut.String())
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "a.og.png")); string(got) != "PNG" {
		t.Errorf("picture = %q", got)
	}
	html, _ := os.ReadFile(filepath.Join(dir, "a.html"))
	for _, want := range []string{
		`<meta property="og:url" content="https://example.com/talks/a.html?v=1">`,
		`<meta property="og:image" content="https://example.com/talks/a.og.png">`,
		`<meta property="og:image:width" content="1200">`,
		`<meta name="twitter:card" content="summary_large_image">`,
	} {
		if !strings.Contains(string(html), want) {
			t.Errorf("output does not contain %q", want)
		}
	}
	oembed, _ := os.ReadFile(filepath.Join(dir, "a.oembed.json"))
	if !strings.Contains(string(oembed), `"thumbnail_url": "https://example.com/talks/a.og.png"`) {
		t.Errorf("oEmbed has no thumbnail\n%s", oembed)
	}

	// The picture is taken from the title page alone, without the page number.
	page, err := os.ReadFile(shown)
	if err != nil {
		t.Fatalf("the page shown to the browser: %v", err)
	}
	if !strings.Contains(string(page), "Cover") || strings.Contains(string(page), "First") || strings.Contains(string(page), "Last") {
		t.Errorf("the picture is not taken from the title page alone")
	}
	if !strings.Contains(string(page), ".page-number { display: none !important; }") || strings.Contains(string(page), "og:") {
		t.Errorf("the page shown to the browser is not a still")
	}
}

// With several inputs the URL is the directory of the HTML files.
func TestURLSeveral(t *testing.T) {
	dir := t.TempDir()
	fakeBrowser(t, dir)
	for _, name := range []string{"a.md", "b c.md"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(fullFrontMatter+"# A\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var out, errOut bytes.Buffer
	if code := run([]string{"--url", "https://example.com/talks", filepath.Join(dir, "a.md"), filepath.Join(dir, "b c.md")}, &out, &errOut); code != 0 {
		t.Fatalf("code %d: %s", code, errOut.String())
	}
	for name, want := range map[string]string{
		"a.html":   `<meta property="og:url" content="https://example.com/talks/a.html">`,
		"b c.html": `<meta property="og:image" content="https://example.com/talks/b%20c.og.png">`,
	} {
		html, _ := os.ReadFile(filepath.Join(dir, name))
		if !strings.Contains(string(html), want) {
			t.Errorf("%s does not contain %q", name, want)
		}
	}
}

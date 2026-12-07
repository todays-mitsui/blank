package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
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

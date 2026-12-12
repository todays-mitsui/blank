// Package build compiles one manuscript into an HTML file.
package build

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/todays-mitsui/blank/internal/manuscript"
	"github.com/todays-mitsui/blank/internal/render"
)

// Options are the settings of one compilation.
type Options struct {
	// Input is the path of the manuscript.
	Input string
	// Output is the value of --output: a file, a directory, "-" for standard
	// output, or empty for the default.
	Output string
	// Style is the value of --style, or empty.
	Style string
	// ImageDir is the value of --image-dir, or empty to embed images.
	ImageDir string
	// URL is the address the HTML will be published at (--url), or empty.
	// With it, the HTML carries the metadata other sites read (Open Graph,
	// oEmbed), and the files that metadata points to are written next to it.
	URL string

	Stdout io.Writer
	Stderr io.Writer
}

// Result describes a finished compilation.
type Result struct {
	// Output is the path of the HTML file; empty when written to standard output.
	Output string
	// Extra lists the other files written next to the HTML (--url).
	Extra []string
	// Watched lists the files the output depends on.
	Watched []string
}

// Run compiles the manuscript. A returned error is already formatted for the user.
func Run(opts Options) (*Result, error) {
	in := opts.Input
	dir := filepath.Dir(in)
	name := strings.TrimSuffix(filepath.Base(in), filepath.Ext(in))
	res := &Result{Watched: []string{in}}

	warn := func(line int, msg string) {
		if line > 0 {
			fmt.Fprintf(opts.Stderr, "%s:%d: warning: %s\n", in, line, msg)
		} else {
			fmt.Fprintf(opts.Stderr, "%s: warning: %s\n", in, msg)
		}
	}
	fail := func(err error) error {
		var me *manuscript.Error
		if errors.As(err, &me) && me.Line > 0 {
			return fmt.Errorf("%s:%d: %s", in, me.Line, me.Msg)
		}
		return fmt.Errorf("%s: %s", in, err)
	}

	data, err := os.ReadFile(in)
	if err != nil {
		return res, err
	}

	// The style is decided first, so that a manuscript with an error is
	// still watched together with its style.
	stylePath, generate := opts.Style, false
	if stylePath == "" {
		// A CSS file named after the manuscript comes before style.css. It
		// is watched even while it is missing, so that creating it compiles
		// the manuscript again.
		own := filepath.Join(dir, name+".css")
		res.Watched = append(res.Watched, own)
		if _, err := os.Stat(own); errors.Is(err, os.ErrNotExist) {
			stylePath, generate = filepath.Join(dir, "style.css"), true
		} else {
			stylePath = own
		}
	}
	if !slices.Contains(res.Watched, stylePath) {
		res.Watched = append(res.Watched, stylePath)
	}

	doc, err := manuscript.Read(data, name)
	if err != nil {
		return res, fail(err)
	}

	// Write the missing front matter keys into the manuscript.
	if len(doc.Missing) > 0 {
		filled := doc.Fill()
		if err := writeKeepingMode(in, filled); err != nil {
			warn(0, fmt.Sprintf("cannot add front matter to the manuscript (%v); using the default values", err))
		} else {
			fmt.Fprintf(opts.Stderr, "added front matter to %s: %s\n", in, strings.Join(doc.Missing, ", "))
			if doc, err = manuscript.Read(filled, name); err != nil {
				return res, fail(err)
			}
		}
	}
	for _, w := range doc.Warnings {
		warn(w.Line, w.Msg)
	}

	pages, warnings, err := manuscript.Pages(doc.Body, doc.BodyLine)
	if err != nil {
		return res, fail(err)
	}
	for _, w := range warnings {
		warn(w.Line, w.Msg)
	}

	style, err := readStyle(opts, stylePath, generate, warn)
	if err != nil {
		return res, err
	}

	out := OutputPath(opts)

	images := &render.Images{BaseDir: dir, Warn: func(msg string) { warn(0, msg) }}
	if opts.ImageDir != "" {
		images.Dir = filepath.Join(filepath.Dir(out), opts.ImageDir)
		images.Ref = filepath.ToSlash(opts.ImageDir)
	}

	ropts := render.Options{
		FrontMatter: doc.FrontMatter,
		Style:       style,
		Images:      images,
		Warn:        func(msg string) { warn(0, msg) },
	}
	page, err := render.HTML(pages, ropts)
	if err != nil {
		return res, fail(err)
	}
	// The files for --url are written only once the manuscript is known to
	// compile; the HTML is then rendered again with what it says about them.
	if opts.URL != "" && out != "-" {
		imageFiles, embedded := images.Files, images.Embedded
		meta, err := share(opts, out, pages, ropts, warn, res)
		if err != nil {
			return res, err
		}
		ropts.Meta = meta
		quiet := *images
		quiet.Warn = func(string) {}
		ropts.Images, ropts.Warn = &quiet, func(string) {}
		if page, err = render.HTML(pages, ropts); err != nil {
			return res, fail(err)
		}
		images.Files, images.Embedded = imageFiles, embedded
	}
	res.Watched = append(res.Watched, images.Files...)

	if images.Embedded > render.EmbedWarnBytes {
		warn(0, fmt.Sprintf("embedded images total %d MB; consider --image-dir to keep them outside the HTML", images.Embedded>>20))
	}

	if out == "-" {
		_, err := io.WriteString(opts.Stdout, page)
		return res, err
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return res, err
	}
	if err := os.WriteFile(out, []byte(page), 0o644); err != nil {
		return res, err
	}
	res.Output = out
	return res, nil
}

// readStyle returns the CSS that decides the look. With generate, a missing
// file is written with the default style: that is the style.css next to the
// manuscript, when neither --style nor a CSS file named after the manuscript
// decides the look.
func readStyle(opts Options, path string, generate bool, warn func(int, string)) (string, error) {
	data, err := os.ReadFile(path)
	if err == nil {
		return string(data), nil
	}
	if !generate || !errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("cannot read the style file: %v", err)
	}
	if err := os.WriteFile(path, []byte(render.DefaultStyle), 0o644); err != nil {
		warn(0, fmt.Sprintf("cannot generate style.css (%v); using the built-in default style", err))
	} else {
		fmt.Fprintf(opts.Stderr, "generated style.css: %s\n", path)
	}
	return render.DefaultStyle, nil
}

func writeKeepingMode(path string, data []byte) error {
	mode := os.FileMode(0o644)
	if fi, err := os.Stat(path); err == nil {
		mode = fi.Mode().Perm()
	}
	return os.WriteFile(path, data, mode)
}

// OutputPath returns where Run writes the HTML of the manuscript: a path, or
// "-" for standard output.
func OutputPath(opts Options) string {
	in, flag := opts.Input, opts.Output
	dir := filepath.Dir(in)
	name := strings.TrimSuffix(filepath.Base(in), filepath.Ext(in)) + ".html"
	switch {
	case flag == "":
		return filepath.Join(dir, name)
	case flag == "-":
		return "-"
	case strings.HasSuffix(flag, "/") || strings.HasSuffix(flag, string(filepath.Separator)):
		return filepath.Join(flag, name)
	}
	if fi, err := os.Stat(flag); err == nil && fi.IsDir() {
		return filepath.Join(flag, name)
	}
	return flag
}

// Command blank turns Markdown files into presentation slides (HTML).
package main

import (
	_ "embed"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"time"

	"github.com/todays-mitsui/blank/internal/build"
)

//go:embed doc/grammar.ja.md
var grammarJA string

//go:embed doc/grammar.en.md
var grammarEN string

// version is set at build time with -ldflags "-X main.version=...".
var version = ""

const usage = `blank turns Markdown files into presentation slides (HTML).

Usage:
  blank [flags] <input.md>...

Flags:
      --style <path>       CSS file that decides the look
                           (default: <input name>.css, then style.css, next to
                           the input; style.css is generated if both are missing)
  -o, --output <path>      output file or directory ("-" for standard output);
                           a directory when several inputs are given
  -w, --watch              compile again whenever a file changes
      --open               open the result in the browser
      --image-dir <dir>    copy images into this directory instead of embedding them
      --url <url>          full URL the HTML will be published at, or of its
                           directory (ends with "/", or several inputs are given);
                           adds the metadata for link previews (Open Graph, oEmbed)
                           and writes the files it needs
      --grammar [ja|en]    print the manuscript grammar as Markdown (default: en)
      --version            print the version
  -h, --help               print this help
`

type usageError struct{ msg string }

func (e *usageError) Error() string { return e.msg }

type config struct {
	inputs   []string
	output   string
	style    string
	imageDir string
	url      string
	watch    bool
	open     bool
	help     bool
	version  bool
	grammar  string // "", "ja" or "en"
}

func parseArgs(args []string) (*config, error) {
	c := &config{}
	var inputs []string

	// value returns the value of a flag given as --flag=value or --flag value.
	value := func(name, inline string, hasInline bool, i *int) (string, error) {
		if hasInline {
			return inline, nil
		}
		if *i+1 >= len(args) {
			return "", &usageError{fmt.Sprintf("flag %s needs a value", name)}
		}
		*i++
		return args[*i], nil
	}

	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			inputs = append(inputs, args[i+1:]...)
			break
		}
		if a == "-" || !strings.HasPrefix(a, "-") {
			inputs = append(inputs, a)
			continue
		}
		name, inline, hasInline := strings.Cut(a, "=")
		var err error
		switch name {
		case "-h", "--help":
			c.help = true
		case "--version":
			c.version = true
		case "-w", "--watch":
			c.watch = true
		case "--open":
			c.open = true
		case "-o", "--output":
			c.output, err = value(name, inline, hasInline, &i)
		case "--style":
			c.style, err = value(name, inline, hasInline, &i)
		case "--image-dir":
			c.imageDir, err = value(name, inline, hasInline, &i)
		case "--url":
			if c.url, err = value(name, inline, hasInline, &i); err == nil {
				err = checkURL(c.url)
			}
		case "--grammar":
			lang := "en"
			if hasInline {
				lang = inline
			} else if i+1 < len(args) && (args[i+1] == "ja" || args[i+1] == "en") {
				i++
				lang = args[i]
			}
			if lang != "ja" && lang != "en" {
				return nil, &usageError{fmt.Sprintf("unknown language %q for --grammar (use ja or en)", lang)}
			}
			c.grammar = lang
		default:
			return nil, &usageError{fmt.Sprintf("unknown flag %s", name)}
		}
		if err != nil {
			return nil, err
		}
	}

	if c.help || c.version || c.grammar != "" {
		return c, nil
	}
	if len(inputs) == 0 {
		return nil, &usageError{"no input file"}
	}
	for _, in := range inputs {
		if in == "-" {
			return nil, &usageError{"reading the manuscript from standard input is not supported"}
		}
	}
	c.inputs = expandInputs(inputs)

	if c.output == "-" {
		switch {
		case len(c.inputs) > 1:
			return nil, &usageError{"--output - cannot be used with several input files"}
		case c.watch:
			return nil, &usageError{"--watch cannot be used with --output -"}
		case c.open:
			return nil, &usageError{"--open cannot be used with --output -"}
		case c.imageDir != "":
			return nil, &usageError{"--image-dir cannot be used with --output -"}
		case c.url != "":
			return nil, &usageError{"--url cannot be used with --output -"}
		}
	}
	return c, nil
}

// checkURL reports whether s can be the address of the published HTML.
func checkURL(s string) error {
	u, err := url.Parse(s)
	switch {
	case err != nil:
		return &usageError{fmt.Sprintf("--url %s is not a URL", s)}
	case (u.Scheme != "http" && u.Scheme != "https") || u.Host == "":
		return &usageError{fmt.Sprintf("--url %s must be a full URL that starts with http:// or https://", s)}
	case u.Fragment != "" || strings.HasSuffix(s, "#"):
		return &usageError{fmt.Sprintf("--url %s must not have a fragment (#...)", s)}
	}
	return nil
}

// expandInputs expands the patterns the shell left as they are (as on
// Windows, or when quoted) and drops the paths given more than once.
func expandInputs(args []string) []string {
	var out []string
	seen := map[string]bool{}
	add := func(p string) {
		if k := filepath.Clean(p); !seen[k] {
			seen[k] = true
			out = append(out, p)
		}
	}
	for _, a := range args {
		if strings.ContainsAny(a, "*?[") {
			if _, err := os.Lstat(a); err != nil {
				if matches, _ := filepath.Glob(a); len(matches) > 0 {
					for _, m := range matches {
						add(m)
					}
					continue
				}
			}
		}
		add(a)
	}
	return out
}

// plan returns the settings of the compilation of each input.
func plan(c *config, stdout, stderr io.Writer) ([]build.Options, error) {
	output := c.output
	if len(c.inputs) > 1 && output != "" {
		// Several inputs cannot share one file: the output is a directory.
		if fi, err := os.Stat(output); err == nil && !fi.IsDir() {
			return nil, &usageError{fmt.Sprintf("--output %s is not a directory (several input files are given)", output)}
		}
		if !strings.HasSuffix(output, "/") && !strings.HasSuffix(output, string(filepath.Separator)) {
			output += "/"
		}
	}

	// A URL that ends with "/" is the directory the HTML is published in,
	// as with --output. Several inputs cannot share one URL either: it is
	// then always their directory.
	var base *url.URL
	if c.url != "" {
		u, _ := url.Parse(c.url)
		if dir := u.Path == "" || strings.HasSuffix(u.Path, "/"); dir || len(c.inputs) > 1 {
			base = u
			base.RawQuery = ""
			if !dir {
				base.Path += "/"
				base.RawPath = ""
			}
		}
	}

	all := make([]build.Options, 0, len(c.inputs))
	from := map[string]string{}
	for _, in := range c.inputs {
		opts := build.Options{
			Input:    in,
			Output:   output,
			Style:    c.style,
			ImageDir: c.imageDir,
			URL:      c.url,
			Stdout:   stdout,
			Stderr:   stderr,
		}
		if out := build.OutputPath(opts); out != "-" {
			key := out
			if abs, err := filepath.Abs(out); err == nil {
				key = abs
			}
			if other, ok := from[key]; ok {
				return nil, &usageError{fmt.Sprintf("%s and %s would both be written to %s", other, in, out)}
			}
			from[key] = in
			if base != nil {
				opts.URL = base.JoinPath(filepath.Base(out)).String()
			}
		}
		all = append(all, opts)
	}
	return all, nil
}

func versionString() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	c, err := parseArgs(args)
	if err != nil {
		fmt.Fprintf(stderr, "blank: %v\n\n%s", err, usage)
		return 2
	}
	switch {
	case c.help:
		fmt.Fprint(stdout, usage)
		return 0
	case c.version:
		fmt.Fprintln(stdout, "blank "+versionString())
		return 0
	case c.grammar == "ja":
		fmt.Fprint(stdout, grammarJA)
		return 0
	case c.grammar == "en":
		fmt.Fprint(stdout, grammarEN)
		return 0
	}

	all, err := plan(c, stdout, stderr)
	if err != nil {
		fmt.Fprintf(stderr, "blank: %v\n\n%s", err, usage)
		return 2
	}

	// An error in one manuscript does not stop the others.
	targets := make([]*target, 0, len(all))
	failed, missing := false, false
	for _, opts := range all {
		t := &target{opts: opts}
		res, err := build.Run(opts)
		if res != nil {
			t.paths = res.Watched
		}
		if err != nil {
			fmt.Fprintf(stderr, "blank: %v\n", err)
			failed = true
			missing = missing || errors.Is(err, os.ErrNotExist)
			t.openPending = c.open
		} else {
			report(stderr, res)
			if c.open {
				openBrowser(stderr, res.Output)
			}
		}
		targets = append(targets, t)
	}
	if !c.watch {
		if failed {
			return 1
		}
		return 0
	}
	// With --watch, an error does not end the run: wait for the next change.
	if missing {
		return 1
	}
	return watch(targets, stderr)
}

func report(stderr io.Writer, res *build.Result) {
	if res.Output != "" {
		fmt.Fprintf(stderr, "wrote %s\n", res.Output)
	}
	for _, p := range res.Extra {
		fmt.Fprintf(stderr, "wrote %s\n", p)
	}
}

type stamp struct {
	mod  time.Time
	size int64
	ok   bool
}

func snapshot(paths []string) map[string]stamp {
	m := make(map[string]stamp, len(paths))
	for _, p := range paths {
		if fi, err := os.Stat(p); err == nil {
			m[p] = stamp{mod: fi.ModTime(), size: fi.Size(), ok: true}
		} else {
			m[p] = stamp{}
		}
	}
	return m
}

func changed(a, b map[string]stamp) bool {
	if len(a) != len(b) {
		return true
	}
	for p, s := range a {
		if b[p] != s {
			return true
		}
	}
	return false
}

// target is one manuscript under --watch.
type target struct {
	opts  build.Options
	paths []string
	last  map[string]stamp
	// openPending is set while the browser is still to be opened, because
	// no compilation has succeeded yet.
	openPending bool
}

// watch compiles a manuscript again whenever one of the files it depends on
// changes. The snapshots are taken after the compilations, so the files
// blank writes itself (front matter, style.css) do not start another one.
func watch(targets []*target, stderr io.Writer) int {
	fmt.Fprintln(stderr, "watching for changes (Ctrl+C to stop)")
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt)

	for _, t := range targets {
		t.last = snapshot(t.paths)
	}
	tick := time.NewTicker(300 * time.Millisecond)
	defer tick.Stop()

	for {
		select {
		case <-interrupt:
			return 0
		case <-tick.C:
		}
		var dirty []*target
		for _, t := range targets {
			if changed(t.last, snapshot(t.paths)) {
				dirty = append(dirty, t)
			}
		}
		if len(dirty) == 0 {
			continue
		}
		// Let the editor finish writing.
		time.Sleep(50 * time.Millisecond)
		for _, t := range dirty {
			r, err := build.Run(t.opts)
			if err != nil {
				fmt.Fprintf(stderr, "blank: %v\n", err)
			} else {
				report(stderr, r)
				if t.openPending {
					openBrowser(stderr, r.Output)
					t.openPending = false
				}
			}
			if r != nil && len(r.Watched) > 0 {
				t.paths = r.Watched
			}
		}
		for _, t := range dirty {
			t.last = snapshot(t.paths)
		}
	}
}

func openBrowser(stderr io.Writer, path string) {
	if path == "" {
		return
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", abs)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", abs)
	default:
		cmd = exec.Command("xdg-open", abs)
	}
	if err := cmd.Start(); err != nil {
		fmt.Fprintf(stderr, "blank: cannot open the browser: %v\n", err)
		return
	}
	go func() { _ = cmd.Wait() }()
}

// Package manuscript reads a blank manuscript: its front matter and its
// division into pages and columns. See doc/grammar.ja.md.
package manuscript

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// FrontMatter holds the settings of a manuscript, with defaults applied.
type FrontMatter struct {
	Title   string
	AspectW int
	AspectH int
	Mode    string
	// Justify is the horizontal position of the body: "start" (left),
	// "center" or "end" (right).
	Justify string
	Lang    string
	Breaks  bool
}

// Keys lists the front matter keys in the order they are written out.
var Keys = []string{"title", "aspect-ratio", "mode", "justify-content", "lang", "breaks"}

// Error is a problem in the manuscript at a given line (1-based; 0 if unknown).
type Error struct {
	Line int
	Msg  string
}

func (e *Error) Error() string { return e.Msg }

func errorf(line int, format string, args ...any) *Error {
	return &Error{Line: line, Msg: fmt.Sprintf(format, args...)}
}

// Warning is a non-fatal problem in the manuscript.
type Warning struct {
	Line int
	Msg  string
}

// Doc is a manuscript split into its front matter and its body lines.
type Doc struct {
	FrontMatter FrontMatter
	// Missing lists the keys that are not written in the front matter.
	Missing []string
	// Body holds the lines after the front matter, without line endings.
	Body []string
	// BodyLine is the 1-based line number of Body[0] in the file.
	BodyLine int
	Warnings []Warning

	bom     string
	newline string
	lines   []string
	// closing is the index in lines of the closing "---", or -1 without front matter.
	closing int
}

const bom = "\xEF\xBB\xBF"

var aspectRe = regexp.MustCompile(`^([0-9]+):([0-9]+)$`)

// Read splits data into front matter and body. name is the file name of the
// manuscript without its extension; it is the default title.
func Read(data []byte, name string) (*Doc, error) {
	d := &Doc{closing: -1, newline: "\n"}
	s := string(data)
	if strings.HasPrefix(s, bom) {
		d.bom = bom
		s = s[len(bom):]
	}
	if strings.Contains(s, "\r\n") {
		d.newline = "\r\n"
	}
	d.lines = strings.Split(s, "\n")
	for i, l := range d.lines {
		d.lines[i] = strings.TrimSuffix(l, "\r")
	}

	d.FrontMatter = FrontMatter{Title: name, AspectW: 16, AspectH: 9, Mode: "light", Justify: "center", Lang: "ja", Breaks: true}
	present := map[string]bool{}

	if len(d.lines) > 0 && strings.TrimRight(d.lines[0], " \t") == "---" {
		for i := 1; i < len(d.lines); i++ {
			if strings.TrimRight(d.lines[i], " \t") == "---" {
				d.closing = i
				break
			}
		}
		if d.closing < 0 {
			return nil, errorf(1, "front matter is not closed (no closing \"---\")")
		}
		if err := d.readYAML(strings.Join(d.lines[1:d.closing], "\n"), present); err != nil {
			return nil, err
		}
		d.Body = d.lines[d.closing+1:]
		d.BodyLine = d.closing + 2
	} else {
		d.Body = d.lines
		d.BodyLine = 1
	}

	for _, k := range Keys {
		if !present[k] {
			d.Missing = append(d.Missing, k)
		}
	}
	return d, nil
}

func (d *Doc) readYAML(src string, present map[string]bool) error {
	var root yaml.Node
	if err := yaml.Unmarshal([]byte(src), &root); err != nil {
		return errorf(1, "front matter is not valid YAML: %v", err)
	}
	if len(root.Content) == 0 {
		return nil
	}
	m := root.Content[0]
	if m.Kind != yaml.MappingNode {
		return errorf(2, "front matter must be a mapping of keys to values")
	}
	fm := &d.FrontMatter
	for i := 0; i+1 < len(m.Content); i += 2 {
		k, v := m.Content[i], m.Content[i+1]
		line := k.Line + 1
		empty := v.Kind == yaml.ScalarNode && (v.Tag == "!!null" || v.Value == "")
		switch k.Value {
		case "title":
			present["title"] = true
			if empty {
				break
			}
			if v.Kind != yaml.ScalarNode {
				return errorf(line, "title must be a string")
			}
			fm.Title = v.Value
		case "aspect-ratio":
			present["aspect-ratio"] = true
			if empty {
				break
			}
			sub := aspectRe.FindStringSubmatch(v.Value)
			if v.Kind != yaml.ScalarNode || sub == nil {
				return errorf(line, "aspect-ratio must be written as width:height, like 16:9")
			}
			w, _ := strconv.Atoi(sub[1])
			h, _ := strconv.Atoi(sub[2])
			if w <= 0 || h <= 0 {
				return errorf(line, "aspect-ratio must use positive integers, like 16:9")
			}
			fm.AspectW, fm.AspectH = w, h
		case "mode":
			present["mode"] = true
			if empty {
				break
			}
			if v.Value != "light" && v.Value != "dark" {
				return errorf(line, "mode must be light or dark")
			}
			fm.Mode = v.Value
		case "justify-content":
			present["justify-content"] = true
			if empty {
				break
			}
			if v.Value != "start" && v.Value != "center" && v.Value != "end" {
				return errorf(line, "justify-content must be start, center or end")
			}
			fm.Justify = v.Value
		case "lang":
			present["lang"] = true
			if empty {
				break
			}
			if v.Kind != yaml.ScalarNode {
				return errorf(line, "lang must be a string")
			}
			fm.Lang = v.Value
		case "breaks":
			present["breaks"] = true
			if empty {
				break
			}
			var b bool
			if v.Kind != yaml.ScalarNode || v.Decode(&b) != nil {
				return errorf(line, "breaks must be true or false")
			}
			fm.Breaks = b
		default:
			d.Warnings = append(d.Warnings, Warning{Line: line, Msg: fmt.Sprintf("unknown front matter key %q is ignored", k.Value)})
		}
	}
	return nil
}

// Fill returns the manuscript with the missing front matter keys added with
// their default values. Nothing else in the manuscript changes.
func (d *Doc) Fill() []byte {
	if len(d.Missing) == 0 {
		return []byte(d.bom + strings.Join(d.lines, d.newline))
	}
	var add []string
	for _, k := range d.Missing {
		add = append(add, k+": "+d.defaultValue(k))
	}
	var out []string
	if d.closing < 0 {
		out = append(out, "---")
		out = append(out, add...)
		out = append(out, "---", "")
		out = append(out, d.lines...)
	} else {
		out = append(out, d.lines[:d.closing]...)
		out = append(out, add...)
		out = append(out, d.lines[d.closing:]...)
	}
	return []byte(d.bom + strings.Join(out, d.newline))
}

func (d *Doc) defaultValue(key string) string {
	fm := d.FrontMatter
	switch key {
	case "title":
		b, err := yaml.Marshal(fm.Title)
		if err != nil {
			return strconv.Quote(fm.Title)
		}
		return strings.TrimRight(string(b), "\n")
	case "aspect-ratio":
		return fmt.Sprintf("%d:%d", fm.AspectW, fm.AspectH)
	case "mode":
		return fm.Mode
	case "justify-content":
		return fm.Justify
	case "lang":
		return fm.Lang
	case "breaks":
		return strconv.FormatBool(fm.Breaks)
	}
	return ""
}

package manuscript

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// ItemKind is the kind of one line of content.
type ItemKind int

const (
	// Text is a line that is converted as Markdown.
	Text ItemKind = iota
	// Spacer is a "." or "_" line: one line of empty space.
	Spacer
)

// Item is one line of content in a region.
type Item struct {
	Kind ItemKind
	Text string
	// Raw marks a line inside a code fence (including the fence lines).
	Raw  bool
	Line int
}

// Page is one slide.
type Page struct {
	Line int
	// Body is the content of a page without columns.
	Body []Item
	// Header is the content above the columns of a page with columns.
	Header  []Item
	Columns [][]Item
	// Ratios holds the width ratio of each column; empty without columns.
	Ratios []int

	Title  bool
	Ignore bool
	Skip   bool
	Notes  []string
}

// HasColumns reports whether the page has a column directive.
func (p *Page) HasColumns() bool { return len(p.Ratios) > 0 }

type tokenKind int

const (
	tBlank tokenKind = iota
	tText
	tRaw
	tSpacer
	tColumns
	tComment
)

type token struct {
	kind   tokenKind
	text   string
	line   int
	ratios []int
	config map[string]bool
	note   string
}

var (
	fenceOpenRe   = regexp.MustCompile("^[ \t]*(`{3,}|~{3,})(.*)$")
	hrRe          = regexp.MustCompile(`^-{3,}$`)
	columnsRe     = regexp.MustCompile(`^[0-9]+([ \t]*\|[ \t]*[0-9]+)+$`)
	shortConfigRe = regexp.MustCompile(`^(title|ignore|skip)(?:[ \t]*:[ \t]*(true|false))?$`)
)

var configKeys = map[string]bool{"title": true, "ignore": true, "skip": true}

// Pages divides the body lines of a manuscript into pages. firstLine is the
// 1-based line number of lines[0].
func Pages(lines []string, firstLine int) ([]Page, []Warning, error) {
	p := &pageParser{}
	tokens, err := p.tokenize(lines, firstLine)
	if err != nil {
		return nil, nil, err
	}
	pages, err := p.assemble(splitBlocks(tokens))
	if err != nil {
		return nil, nil, err
	}
	return pages, p.warnings, nil
}

type pageParser struct {
	warnings []Warning
}

func (p *pageParser) warnf(line int, format string, args ...any) {
	p.warnings = append(p.warnings, Warning{Line: line, Msg: fmt.Sprintf(format, args...)})
}

// endsWithJoin reports whether s ends with an odd number of backslashes.
func endsWithJoin(s string) bool {
	n := 0
	for i := len(s) - 1; i >= 0 && s[i] == '\\'; i-- {
		n++
	}
	return n%2 == 1
}

func (p *pageParser) tokenize(lines []string, firstLine int) ([]token, error) {
	var tokens []token
	// A trailing empty string is the end of the last line, not a line.
	if n := len(lines); n > 0 && lines[n-1] == "" {
		lines = lines[:n-1]
	}

	inFence := false
	var fenceChar byte
	var fenceLen, fenceLine int

	for i := 0; i < len(lines); i++ {
		line := firstLine + i
		l := lines[i]

		if inFence {
			tokens = append(tokens, token{kind: tRaw, text: l, line: line})
			t := strings.TrimSpace(l)
			if len(t) >= fenceLen && strings.Trim(t, string(fenceChar)) == "" {
				inFence = false
			}
			continue
		}

		// Join lines: a backslash at the end of a line cancels the line break.
		for endsWithJoin(l) {
			l = l[:len(l)-1]
			if i+1 >= len(lines) {
				break
			}
			i++
			l += lines[i]
		}
		t := strings.TrimSpace(l)

		if m := fenceOpenRe.FindStringSubmatch(l); m != nil && !(m[1][0] == '`' && strings.Contains(m[2], "`")) {
			inFence = true
			fenceChar, fenceLen, fenceLine = m[1][0], len(m[1]), line
			tokens = append(tokens, token{kind: tRaw, text: l, line: line})
			continue
		}

		if strings.HasPrefix(t, "<!--") {
			rest := t[len("<!--"):]
			if end := strings.Index(rest, "-->"); end >= 0 {
				if end+len("-->") == len(rest) {
					tok, err := p.comment(rest[:end], line)
					if err != nil {
						return nil, err
					}
					tokens = append(tokens, tok)
					continue
				}
				// Text follows the comment: plain Markdown.
			} else {
				content := []string{rest}
				closed := false
				for i+1 < len(lines) {
					i++
					c := strings.TrimRight(lines[i], " \t")
					if end := strings.Index(c, "-->"); end >= 0 {
						if end+len("-->") != len(c) {
							return nil, errorf(firstLine+i, "text after the end of a comment (\"-->\") is not allowed")
						}
						content = append(content, c[:end])
						closed = true
						break
					}
					content = append(content, lines[i])
				}
				if !closed {
					return nil, errorf(line, "comment is not closed (no \"-->\")")
				}
				tok, err := p.comment(strings.Join(content, "\n"), line)
				if err != nil {
					return nil, err
				}
				tokens = append(tokens, tok)
				continue
			}
		}

		switch {
		case t == "":
			tokens = append(tokens, token{kind: tBlank, line: line})
		case hrRe.MatchString(t):
			tokens = append(tokens, token{kind: tBlank, line: line})
		case t == "." || t == "_":
			tokens = append(tokens, token{kind: tSpacer, line: line})
		default:
			tokens = append(tokens, token{kind: tText, text: l, line: line})
		}
	}
	if inFence {
		return nil, errorf(fenceLine, "code fence is not closed")
	}
	return tokens, nil
}

// comment classifies the content of an HTML comment.
func (p *pageParser) comment(content string, line int) (token, error) {
	c := strings.TrimSpace(content)
	tok := token{kind: tComment, line: line}

	if columnsRe.MatchString(c) {
		for _, f := range strings.Split(c, "|") {
			n, err := strconv.Atoi(strings.TrimSpace(f))
			if err != nil || n <= 0 {
				return tok, errorf(line, "column ratio must be a positive integer")
			}
			tok.ratios = append(tok.ratios, n)
		}
		tok.kind = tColumns
		return tok, nil
	}

	if strings.HasPrefix(c, "{") {
		var m map[string]any
		if err := json.Unmarshal([]byte(c), &m); err != nil {
			return tok, errorf(line, "page settings are not valid JSON: %v", err)
		}
		tok.config = map[string]bool{}
		keys := make([]string, 0, len(m))
		for k := range m {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if !configKeys[k] {
				p.warnf(line, "unknown page setting %q is ignored", k)
				continue
			}
			b, ok := m[k].(bool)
			if !ok {
				return tok, errorf(line, "page setting %q must be true or false", k)
			}
			tok.config[k] = b
		}
		return tok, nil
	}

	if m := shortConfigRe.FindStringSubmatch(c); m != nil {
		tok.config = map[string]bool{m[1]: m[2] != "false"}
		return tok, nil
	}

	tok.note = c
	return tok, nil
}

func splitBlocks(tokens []token) [][]token {
	var blocks [][]token
	var cur []token
	for _, t := range tokens {
		if t.kind == tBlank {
			if len(cur) > 0 {
				blocks = append(blocks, cur)
				cur = nil
			}
			continue
		}
		cur = append(cur, t)
	}
	if len(cur) > 0 {
		blocks = append(blocks, cur)
	}
	return blocks
}

func isContent(t token) bool {
	return t.kind == tText || t.kind == tRaw || t.kind == tSpacer
}

func hasContent(tokens []token) bool {
	for _, t := range tokens {
		if isContent(t) {
			return true
		}
	}
	return false
}

func items(tokens []token) []Item {
	var out []Item
	for _, t := range tokens {
		switch t.kind {
		case tText:
			out = append(out, Item{Kind: Text, Text: t.text, Line: t.line})
		case tRaw:
			out = append(out, Item{Kind: Text, Text: t.text, Raw: true, Line: t.line})
		case tSpacer:
			out = append(out, Item{Kind: Spacer, Line: t.line})
		}
	}
	return out
}

// applyComments applies the page settings and speaker notes in tokens to pg.
func applyComments(pg *Page, tokens []token) {
	for _, t := range tokens {
		if t.kind != tComment {
			continue
		}
		for k, v := range t.config {
			switch k {
			case "title":
				pg.Title = v
			case "ignore":
				pg.Ignore = v
			case "skip":
				pg.Skip = v
			}
		}
		if t.note != "" {
			pg.Notes = append(pg.Notes, t.note)
		}
	}
}

func (p *pageParser) assemble(blocks [][]token) ([]Page, error) {
	var pages []Page
	// pending holds comment-only blocks; they belong to the next page.
	var pending []token

	for i := 0; i < len(blocks); i++ {
		b := blocks[i]

		col := -1
		for j, t := range b {
			if t.kind != tColumns {
				continue
			}
			if col >= 0 {
				return nil, errorf(t.line, "a block cannot have two column directives")
			}
			col = j
		}

		if col < 0 && !hasContent(b) {
			pending = append(pending, b...)
			continue
		}

		pg := Page{Line: b[0].line}
		applyComments(&pg, pending)
		pending = nil
		applyComments(&pg, b)

		if col < 0 {
			pg.Body = items(b)
			pages = append(pages, pg)
			continue
		}

		pg.Ratios = b[col].ratios
		pg.Header = items(b[:col])
		if rest := b[col+1:]; hasContent(rest) {
			pg.Columns = append(pg.Columns, items(rest))
		}
		for len(pg.Columns) < len(pg.Ratios) {
			if i+1 >= len(blocks) {
				p.warnf(b[col].line, "not enough blocks for %d columns; the missing columns are left empty", len(pg.Ratios))
				for len(pg.Columns) < len(pg.Ratios) {
					pg.Columns = append(pg.Columns, nil)
				}
				break
			}
			i++
			nb := blocks[i]
			for _, t := range nb {
				if t.kind == tColumns {
					return nil, errorf(t.line, "a column cannot contain a column directive")
				}
			}
			applyComments(&pg, nb)
			if hasContent(nb) {
				pg.Columns = append(pg.Columns, items(nb))
			}
		}
		pages = append(pages, pg)
	}

	if len(pending) > 0 && len(pages) > 0 {
		applyComments(&pages[len(pages)-1], pending)
	}
	return pages, nil
}

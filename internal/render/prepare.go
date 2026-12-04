package render

import (
	"regexp"
	"strings"

	"github.com/todays-mitsui/blank/internal/manuscript"
)

var (
	headingRe   = regexp.MustCompile(`^#{1,6}([ \t]|$)`)
	listItemRe  = regexp.MustCompile(`^([-*+]|[0-9]{1,9}[.)])([ \t]+|$)`)
	ruleRe      = regexp.MustCompile(`^(\*[ \t]*){3,}$|^(-[ \t]*){3,}$|^(_[ \t]*){3,}$`)
	delimiterRe = regexp.MustCompile(`^\|?[ \t]*:?-+:?[ \t]*(\|[ \t]*:?-+:?[ \t]*)*\|?$`)
	imageURLRe  = regexp.MustCompile(`^(https?://|\./|\.\./|/)\S*$`)
	imageExtRe  = regexp.MustCompile(`(?i)\.(png|jpe?g|gif|svg|webp|avif)$`)
)

const spacerHTML = `<div class="spacer"></div>`

// indentOf returns the width of the leading whitespace of s (a tab counts as 4).
func indentOf(s string) int {
	n := 0
	for _, r := range s {
		switch r {
		case ' ':
			n++
		case '\t':
			n += 4
		default:
			return n
		}
	}
	return n
}

// IsHeading reports whether the item is an ATX heading line.
func IsHeading(it manuscript.Item) bool {
	return it.Kind == manuscript.Text && !it.Raw && indentOf(it.Text) <= 3 &&
		headingRe.MatchString(strings.TrimSpace(it.Text))
}

// isImageURL reports whether s is nothing but the URL or path of an image.
func isImageURL(s string) bool {
	if !imageURLRe.MatchString(s) {
		return false
	}
	path := s
	if i := strings.IndexAny(path, "?#"); i >= 0 {
		path = path[:i]
	}
	return imageExtRe.MatchString(path)
}

func hasPipe(s string) bool {
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\\':
			i++
		case '|':
			return true
		}
	}
	return false
}

func isDelimiterRow(s string) bool {
	s = strings.TrimSpace(s)
	return strings.Contains(s, "-") && strings.Contains(s, "|") && delimiterRe.MatchString(s)
}

type context int

const (
	ctxNone context = iota
	ctxParagraph
	ctxList
	ctxTable
	ctxQuote
)

// toMarkdown turns the items of a region into Markdown source that
// CommonMark reads the way blank defines it: elements start at a line that
// has their shape and end at a line that does not, with no blank lines
// needed around them.
func toMarkdown(items []manuscript.Item) string {
	var out []string
	emit := func(s string) { out = append(out, s) }
	gap := func() {
		if len(out) > 0 && out[len(out)-1] != "" {
			out = append(out, "")
		}
	}

	ctx := ctxNone
	// contentIndents holds the indent of the item text of each open list level.
	var contentIndents []int
	inList := func(indent int) bool {
		return ctx == ctxList && len(contentIndents) > 0 && indent >= contentIndents[len(contentIndents)-1]
	}

	for i := 0; i < len(items); i++ {
		it := items[i]

		if it.Kind == manuscript.Spacer {
			gap()
			emit(spacerHTML)
			emit("")
			ctx = ctxNone
			contentIndents = nil
			continue
		}

		if it.Raw {
			// A code fence. Inside a list item it stays in the item.
			keep := inList(indentOf(it.Text))
			if !keep {
				gap()
			}
			for ; i < len(items) && items[i].Raw; i++ {
				emit(items[i].Text)
			}
			i--
			if !keep {
				emit("")
				ctx = ctxNone
				contentIndents = nil
			}
			continue
		}

		line := it.Text
		indent := indentOf(line)
		t := strings.TrimSpace(line)

		// A line that is only an image URL becomes an image.
		if strings.HasPrefix(t, `\`) && isImageURL(t[1:]) {
			t = t[1:]
			if strings.HasPrefix(t, "http") {
				t = "<" + t + ">"
			}
			line = strings.Repeat(" ", indent) + t
		} else if isImageURL(t) {
			t = "![](" + t + ")"
			line = strings.Repeat(" ", indent) + t
		}

		// A line without the shape of the open element ends it.
		if ctx == ctxTable && !hasPipe(t) {
			gap()
			ctx = ctxNone
		}
		if ctx == ctxQuote && !strings.HasPrefix(t, ">") {
			gap()
			ctx = ctxNone
		}
		if ctx == ctxTable || ctx == ctxQuote {
			emit(line)
			continue
		}

		isItem := listItemRe.MatchString(t) && !ruleRe.MatchString(t)

		// Inside a list item, everything but a new item is its content.
		if !isItem && inList(indent) {
			emit(line)
			continue
		}

		switch {
		case isItem:
			if ctx != ctxList {
				gap()
				contentIndents = nil
			}
			for len(contentIndents) > 0 && indent < contentIndents[len(contentIndents)-1] {
				contentIndents = contentIndents[:len(contentIndents)-1]
			}
			m := listItemRe.FindStringSubmatch(t)
			spaces := len(m[2])
			if spaces == 0 || spaces > 4 {
				spaces = 1
			}
			contentIndents = append(contentIndents, indent+len(m[1])+spaces)
			ctx = ctxList

		case ruleRe.MatchString(t), headingRe.MatchString(t) && indent <= 3:
			gap()
			emit(line)
			emit("")
			ctx = ctxNone
			contentIndents = nil
			continue

		case strings.HasPrefix(t, ">"):
			gap()
			ctx = ctxQuote
			contentIndents = nil

		case hasPipe(t) && i+1 < len(items) && items[i+1].Kind == manuscript.Text && !items[i+1].Raw && isDelimiterRow(items[i+1].Text):
			gap()
			ctx = ctxTable
			contentIndents = nil

		default:
			if ctx == ctxList {
				for len(contentIndents) > 0 && indent < contentIndents[len(contentIndents)-1] {
					contentIndents = contentIndents[:len(contentIndents)-1]
				}
				if len(contentIndents) == 0 {
					gap()
					ctx = ctxParagraph
				}
			} else {
				ctx = ctxParagraph
			}
		}
		emit(line)
	}
	return strings.Join(out, "\n") + "\n"
}

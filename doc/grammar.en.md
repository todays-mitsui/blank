# blank grammar

This document defines how to write a manuscript (.md). The behavior of the tool is described in [spec.md](./spec.md).

This file is printed as is by `blank --grammar en`. It is written so that you can write a manuscript by reading this file alone.

This is a translation of the Japanese version (grammar.ja.md, `blank --grammar ja`). If the two disagree, trust the Japanese version.

A manuscript is interpreted in two stages.

1. **Slide structure**: the manuscript is read line by line and divided into pages and columns (defined in this file)
2. **Content**: each divided region is converted as Markdown (CommonMark + GFM)

## Minimal example

```markdown
# Title of the talk
## Mitsui

## Today's topics
- Background
- What I built
- What comes next

## The end
Thank you
```

Each of the three chunks separated by blank lines becomes one page.

- Page 1 has only headings, so it appears in the center of the page
- On pages 2 and 3, the heading appears at the top and the body appears in the center below it

## Terms

| Term | Meaning |
|---|---|
| Block | A run of consecutive lines between two separators |
| Page | One slide. It consists of one or more blocks |
| Column | One vertical strip of a page that is divided horizontally |
| Region | The unit that is converted as Markdown: a page body, a header, or a column |

## Separators

Pages and columns are separated by a blank line or by a line that contains only `---`.

- A blank line and a `---` line are treated in exactly the same way
  - You can use either one, and you can mix them
- Pages and columns use the same separator
- Consecutive separators count as one separator (they do not produce an empty page)
  - Blank lines before and after `---` still make one separator
- Separators at the beginning and at the end of the manuscript are ignored

Blank lines alone are enough, but you can add `---` where the page boundary is hard to see. The following two manuscripts mean the same thing.

```markdown
Page 1

<!-- 1 | 1 -->

Page 2, left column

Page 2, right column

Page 3
```

```markdown
Page 1

---

<!-- 1 | 1 -->

Page 2, left column

Page 2, right column

---

Page 3
```

`---` is not a mark for a page boundary. It is only another way to write a blank line. If you write it between columns, the page does not change.

## Joining lines

A `\` at the end of a line cancels the line break that follows it. The `\` and the line break are removed, and the line is joined with the next line into one line.

```markdown
A long sentence can be wrapped in the source \
and still come out as one line in the output
```

This is the same as writing `A long sentence can be wrapped in the source and still come out as one line in the output`.

A line that contains only `\` disappears as a whole. Use it when you want space in the source only and no change in the output.

```markdown
This line and
\
this line are on the same page, with no empty line between them
```

- Only the `\` and the line break are removed. No space is added. If you need a space between words, write it before the `\`
- Leading whitespace of the next line is kept
- This rule is applied before every other rule (lines are joined before the kind of each line is decided)
  - If the line after a line that ends with `\` is a blank line, that blank line is canceled too (it does not act as a separator)
  - You can wrap things that must be written on one line, such as a heading or a table row, in the source
- The rule is not applied inside a code fence, inside a comment, or inside the front matter (the text stays as written)
- To output the character `\` itself at the end of a line, write `\\` (lines are not joined when the number of `\` at the end of the line is even)
- At the end of the last line of the manuscript, the `\` is simply removed

In common Markdown, a `\` at the end of a line has the opposite meaning: "break the line here". In blank it cannot be used with that meaning.

## Kinds of lines

Each line of the manuscript is read from the top and matched against the following table, from the top row down. The lines are the ones that result from joining lines.

| Kind | Condition |
|---|---|
| Inside a fence | From the opening line of a code fence to its closing line |
| Inside a comment | From `<!--` to `-->` of a multi-line HTML comment |
| Blank line | Empty, or whitespace only |
| Separator line | Three or more `-` and nothing else (whitespace before and after is allowed) |
| Spacer | A single `.` or a single `_` and nothing else (whitespace before and after is allowed) |
| Image | Only an image URL ([Images](#images)). With a leading `\`, it becomes the text of the URL |
| Column directive | The form `<!-- 3 \| 2 -->` ([Columns](#columns)) |
| Comment | A line that starts with `<!--`, ends with `-->`, and contains only the comment |
| Text | None of the above |

- Lines inside a fence or inside a comment are not separators, even if they look like a blank line or `---`
- A code fence starts with a line that begins with three or more `` ` `` or `~` (leading whitespace is allowed). It ends with a line of the same character, repeated at least as many times
  - An unclosed code fence is an error (it would swallow all the following pages)
- An indented code block cannot span a blank line. Write code in a fence

## Structure

The structure is written in EBNF. `SEP` is a separator: one or more consecutive blank lines or separator lines.

```ebnf
deck         = [ front-matter ] , [ SEP ] , [ page , { SEP , page } ] , [ SEP ] ;

page         = column-page | simple-page ;

simple-page  = block ;

column-page  = head-block , { SEP , block } ;       (* the number of following blocks is decided by the number of columns *)
head-block   = { line } , COLUMNS , { line } ;      (* before COLUMNS is the header, after it is the first column *)

block        = line , { line } ;                    (* does not contain COLUMNS *)
line         = TEXT | SPACER | COMMENT | fence | comment ;

SEP          = ( BLANK | HR ) , { BLANK | HR } ;

fence        = FENCE-OPEN , { any-line } , FENCE-CLOSE ;
comment      = COMMENT-OPEN , { any-line } , COMMENT-CLOSE ;
```

- A block that contains only comments is not counted as a page or a column ([Comments](#comments))
- A block that contains only `.` or only `_` becomes an empty page (or an empty column, in a column position) ([Spacers](#spacers))

## Front matter

When the first line of the manuscript is `---`, the lines up to the next `---` are read as YAML front matter. These two `---` lines are not separators.

- A `---` on the first line is always the start of the front matter (it is not treated as a separator)
- It is an error if there is no closing `---`, or if the content cannot be read as YAML

```markdown
---
title: Title of the talk
aspect-ratio: 16:9
mode: dark
---
```

| Key | Default | Meaning |
|---|---|---|
| `title` | The file name of the manuscript (without the extension) | The title of the talk. Used for the name of the output file and for the HTML `<title>` |
| `aspect-ratio` | `16:9` | The ratio of width to height of a page |
| `mode` | `light` | The color scheme. `light` (light background) or `dark` (dark background) |
| `justify-content` | `center` | The horizontal position of the body. `start` (left), `center` (center), or `end` (right) |
| `lang` | `ja` | The `lang` attribute of the HTML |
| `breaks` | `true` | Whether a line break inside a paragraph is output as a line break |

- The front matter, and each key in it, can be omitted. What you omit is added to the manuscript with its default value at compile time ([Filling in the front matter](#filling-in-the-front-matter))
- Keys are written in lowercase, with words joined by `-`
- An unknown key produces a warning and is ignored
- A value outside the allowed set is an error (such as `mode: blue`)

### Filling in the front matter

Keys that are not written in the front matter of the manuscript are added to the manuscript with their default values. This lets you see what is in effect by looking at the manuscript.

When there is no front matter, a front matter with every key set to its default value is added at the top of the manuscript. Compiling `article.md` inserts the following at the top.

```markdown
---
title: article
aspect-ratio: 16:9
mode: light
justify-content: center
lang: ja
breaks: true
---

```

- One blank line is inserted after the front matter, and the original content follows unchanged

When there is a front matter but some keys are missing, only the missing keys are added.

```markdown
---
mode: dark
---
```

This becomes the following.

```markdown
---
mode: dark
title: article
aspect-ratio: 16:9
justify-content: center
lang: ja
breaks: true
---
```

- Missing keys are added at the end of the front matter (before the closing `---`), in the order of the table above
- Lines that are already written are not changed (values, order, YAML comments, and unknown keys all stay as they are)
- If a key is written, nothing is added for it even when its value is empty (an empty value is treated as the default)

Common to both cases.

- `title` is set to the file name of the manuscript (without the extension)
  - The name of the output file is the same as before the key was added (`article.html`)
  - `<title>` becomes `article`. Rewrite it if you want the title of the talk there
- Nothing after the front matter is changed, not even one character. The kind of line break (LF or CRLF) follows the original manuscript
- Nothing is written to a manuscript that already has every key
- If the front matter cannot be read as YAML, it is an error and nothing is added
- When keys are added, one line is printed to standard error to say so (with the names of the added keys)
- If the manuscript cannot be written to, a warning is printed and compilation continues with the default values
- Keys are added in the same way when the output goes to standard output (`-o -`)

If you compile while the manuscript is open in an editor, the file is rewritten outside the editor. If the editor asks whether to reload the file, reload it.

When a new version of the tool adds a key, that key is also added at the next compilation.

### `title`

- It becomes the name of the output file (`title: Title of the talk` gives `Title of the talk.html`)
  - The output directory does not change (the same place as the manuscript)
  - When a file name is given with `-o`, `-o` wins
  - Characters that cannot be used in a file name (`/` `\` `:` `*` `?` `"` `<` `>` `|` and control characters) are replaced with `_`
  - Leading and trailing whitespace and `.` are removed. If nothing remains, the file name of the manuscript is used
- It becomes the HTML `<title>`
- When it is not written, the file name of the manuscript (without the extension) is used
  - For `article.md`, the file name is `article.html` and `<title>` is `article`
  - This value is added to the front matter ([Filling in the front matter](#filling-in-the-front-matter))
- The title is never taken from a heading in the manuscript

### `aspect-ratio`

- Written as `width:height`, both positive integers (`16:9`, `4:3`, `16:10`, and so on)
- The height of a page is 1080, and the width is decided from the ratio (1920×1080 for `16:9`, 1440×1080 for `4:3`)
- The value is read as a string (`16:9` is not interpreted as a number)

### `mode`

- `light` is dark text on a light background. `dark` is light text on a dark background
- Only the colors change. The size and placement of text do not change
- The colors of syntax highlighting in code switch together with it

### `justify-content`

- It decides where the chunk of body text sits horizontally
  - `center` is the center, `start` is the left (the same position as the headings), `end` is the right
- Only the position of the chunk changes. Text inside the chunk stays left-aligned. The vertical position stays centered too
- It has no effect on a page with headings only, on a title page, or on a page with columns
- The same value applies to every page. It cannot be changed per page

## Columns

### Column directive

A column directive is a line that contains only a comment of the following form.

```ebnf
COLUMNS = "<!--" , ws , ratio , ws , "|" , ws , ratio , { ws , "|" , ws , ratio } , ws , "-->" ;
ratio   = positive integer ;
ws      = { whitespace } ;
```

- The count of numbers separated by `|` is the number of columns, and the numbers are the ratio of the widths
  - `<!-- 3 | 2 -->` is two columns, left:right = 3:2
  - `<!-- 1 | 1 | 1 -->` is three columns of the same width
  - `<!-- 1 | 2 | 1 -->` is three columns with a wide center
- There is no upper limit on the number of columns
- A comment that contains no `|`, or that contains something other than numbers, is treated as an ordinary comment

### Assigning columns

One page starts from the block that contains a column directive. Let N be the number of columns.

- Lines before the column directive become the **header** of the page (full width, placed above the columns)
- When there are lines after the column directive
  - Those lines become the **first column**
  - The following N−1 blocks become the remaining columns
- When the column directive is the last line of its block
  - The following N blocks become the columns

An example that continues right after the column directive.

```markdown
## Comparing the two
<!-- 3 | 2 -->
Left column
- Width is 3

Right column
- Width is 2

## Next page
```

An example that leaves a blank line after the column directive. The result is the same as above.

```markdown
## Comparing the two
<!-- 3 | 2 -->

Left column
- Width is 3

Right column
- Width is 2

## Next page
```

### Handling mistakes

| Situation | Handling |
|---|---|
| The manuscript ends before there are enough blocks for the columns | Warning. The missing columns are left empty |
| One block has two column directives | Error |
| A block that becomes a column contains a column directive (nesting) | Error |
| A ratio contains `0` | Error |

A forgotten column cannot be detected. The blocks that follow a column directive are taken as columns until there are enough of them.

```markdown
## Meant to be two columns
<!-- 1 | 1 -->
Left column

## Meant to be the next page
```

In this example, `## Meant to be the next page` becomes the right column. `---` is treated the same as a blank line, so writing it in between does not change the result.

## Spacers

A line that contains only `.`, or only `_`, becomes one line of empty space.

- A paragraph or a list is cut before and after the line (it works like a blank line in Markdown)
- Empty space as tall as one line of body text is inserted
- Writing several in a row stacks that many lines of empty space
- There is no difference between `.` and `_`
- Only a line with a single character becomes a spacer. Lines such as `..`, `...`, or `__` are treated as the text or Markdown that is written
- A block that contains only `.` or only `_` becomes an empty page with nothing on it
  - In a column position, it becomes an empty column
- Inside a code fence, it is output as `.` or `_` as written

```markdown
## Adding space
The first paragraph
.
A paragraph after one empty line
.
.
A paragraph after two empty lines
```

An example that puts an empty page in between. Of the three pages, page 2 is empty.

```markdown
## Previous page

.

## Next page
```

## Comments

An HTML comment falls into one of three kinds, depending on its content.

| Content | Handling |
|---|---|
| Numbers separated by `\|` | [Column directive](#columns) |
| A JSON object (starting with `{`), or the short form of `title`, `ignore`, or `skip` | [Page settings](#page-settings) |
| Anything else | [Speaker notes](#speaker-notes) |

- Multi-line comments can be written too. Blank lines and `---` inside them are not separators
- A line is treated as a comment only when it starts with `<!--` and the comment ends with `-->` at the end of the line (whitespace before and after is allowed)
  - A comment in the middle of a line, a line with text after the comment, and `<!--` inside inline code are handled as plain Markdown (they do not become speaker notes)
  - A multi-line comment runs from a line that starts with `<!--` to a line that ends with `-->`
- An unclosed comment is an error
- Comment lines are removed as if they were not there. The lines before and after are connected as they are
- A block that contains only comments does not become a page or a column
  - The page settings and speaker notes in it belong to the **next page**
  - When it is in the middle of columns, they belong to the page that has those columns
  - When it is at the end of the manuscript and there is no next page, they belong to the last page

```markdown
<!-- title -->

# Title of the talk
Mitsui
```

Even with a blank line after the comment, `title` applies to the next page (Title of the talk).

### Page settings

```markdown
<!-- title -->
# Title of the talk
Mitsui

<!-- skip -->
## A page for when there is time left
It is skipped when paging through

<!-- ignore -->
## A page still being written
This page is not output
```

| Key | Meaning |
|---|---|
| `title` | Makes this page a title page |
| `ignore` | Does not output this page |
| `skip` | Outputs the page, but skips it when paging through |

- On a title page, the heading and the body appear together in the center of the page. Its style can also be set apart from other pages
- `title` can be put on any number of pages (the cover, and also section openers)
- It is separate from `title` in the front matter (the string used for the HTML `<title>`)

There are three ways to write a setting, and they all mean the same thing. `title` and `skip` can be written in the same ways.

| Form | Example |
|---|---|
| Key only | `<!-- ignore -->` |
| Key and value | `<!-- ignore:true -->` |
| JSON | `<!-- {"ignore": true} -->` |

```ebnf
page-config = "<!--" , ws , ( key | key-value | json-object ) , ws , "-->" ;
key         = "title" | "ignore" | "skip" ;
key-value   = key , ws , ":" , ws , ( "true" | "false" ) ;
ws          = { whitespace } ;
```

- The key-only form is the same as the value `true`
- Writing `false` as the value cancels the setting (`<!-- ignore:false -->`)
- Keys and values are written in lowercase
- In the short forms, one comment can hold one key. To write two, use separate comments or JSON
  - `<!-- {"skip": true, "ignore": false} -->`
- A setting can be written anywhere in the page
- When a page has several settings, they are combined into one. For the same key, the later one wins

A short form is a page setting only when the whole content of the comment matches the form above exactly.

- `<!-- skip: skip this if time is short -->` and `<!-- ignore this -->` become speaker notes
- You cannot write a speaker note that says only `title`, `ignore`, or `skip`

Handling mistakes.

- A comment that starts with `{` but cannot be read as JSON is an error
- An unknown key in the JSON produces a warning and is ignored
- A JSON value other than `true` or `false` is an error

### Speaker notes

```markdown
## Page
Body text
<!-- Show the real thing here -->
<!--
A note can span several lines

It can contain blank lines
-->
```

- When a page has several notes, they are joined with line breaks in the order written
- Notes are not shown on the screen
- Write a note inside the block of its page. A note separated by a blank line becomes a note of the next page

```markdown
## Page A
Body text
<!-- This is a note of page A -->

<!-- This is a note of page B -->

## Page B
```

## How a page looks

The placement is decided automatically from the content of the page. You do not write placement in the manuscript.

| Content of the page | Placement |
|---|---|
| Has `<!-- title -->` | The heading and the body are placed together in the center of the page. Text is centered too |
| Headings only | The headings are placed in the center of the page |
| Headings and body | The headings are placed at the top, and the body in the center of the area below |
| Body only | The body is placed in the center of the page |
| Has columns | What comes before the column directive is placed at the top, and the columns side by side below it |
| `.` only | Nothing is output (an empty page) |

- "Headings" means the headings written consecutively at the start of the page (`#`, `##`, and so on). The level does not matter
- The body stays left-aligned and is placed in the center as one chunk
- The horizontal position of the body can be changed with `justify-content` in the front matter (`start` for the left, `end` for the right)
- When the content does not fit in the page, it is shrunk automatically (down to 60%). Whatever still does not fit is cut off

A guide to how much to write on one page.

- Up to 6 to 8 lines of body text
- Up to 2 or 3 columns
- A table of up to about 5 rows × 4 columns
- Up to about 15 lines of code

## Markdown content

Each region is converted as CommonMark + GFM. Only the differences from plain Markdown are listed here.

### Line breaks

A line break inside a paragraph becomes a line break as it is. You do not need to write two spaces at the end of the line.

Where you do not want a line break, write `\` at the end of the line to join it with the next line ([Joining lines](#joining-lines)).

With `breaks: false` in the front matter, a line break becomes a space (the same as ordinary Markdown). To insert a line break in that case, write two spaces at the end of the line, or write `<br>`. A `\` at the end of a line means "join lines" regardless of the value of `breaks`.

```markdown
Line 1
Line 2
```

### Code blocks

Writing a language after the fence turns on syntax highlighting. A fence can contain blank lines.

````markdown
## Code
```go
func main() {

	fmt.Println("hello")
}
```
````

### Images

An image can be placed with `![alt text](URL)`. In addition, a line that contains only an image URL becomes an image as it is.

```markdown
## Architecture
https://example.com/images/architecture.png
```

This is the same as writing the following.

```markdown
## Architecture
![](https://example.com/images/architecture.png)
```

A line that contains only an image URL is a line whose whole content, without leading and trailing whitespace, is one of the following.

- A URL that starts with `http://` or `https://`
- A file path that starts with `./`, `../`, or `/`

In addition, its path part must end with an image extension.

- The extensions are `.png` `.jpg` `.jpeg` `.gif` `.svg` `.webp` `.avif` (case-insensitive)
- What comes after `?` or `#` in a URL is not part of the extension check
  - `https://example.com/a.png?w=800` becomes an image
- A line that contains whitespace is not a target

What is not a target.

- A line with characters other than the URL (`- https://example.com/a.png` or `Figure: https://example.com/a.png`)
- A URL whose extension is not an image extension (it becomes an ordinary link)
- Inside a code fence

To output the URL as text instead of an image, put `\` at the start of the line.

```markdown
\https://example.com/a.png
\./images/a.png
```

- The URL without the leading `\` is output as text
  - A URL with `http://` or `https://` becomes a link. A file path becomes plain text
- Do not put whitespace between the `\` and the URL
- The `\` is removed only when the rest is a line that contains only an image URL
  - A `\` on any other line is handled as in Markdown

### QR codes

In the image syntax, an alt text of `qr` turns the URL into a QR code.

```markdown
![qr](https://example.com/slides)
```

In the output, the original URL is added as text below the QR code.

```
[QR code here]
https://example.com/slides
```

Other syntax outputs what is written as it is, but only here, text that is not written (the URL) is added.

- This applies only when the alt text is exactly `qr` (case-insensitive)
- The URL is not limited to `http://` or `https://`. The string as written is turned into the QR code
- It can be written inside a paragraph or on a line of its own
- The QR code and the URL are handled as one unit (they are not broken apart or separated)
- The URL is output as written (it is not abbreviated or shortened)
- The QR code is black on white even when `mode` is `dark` (so that it stays readable by a scanner)
- Change the size with `.qr` in `style.css`. To hide the URL, hide `.qr-url`

An example combined with columns.

```markdown
## Materials are here
<!-- 2 | 1 -->
- Slides
- Sample code

![qr](https://example.com/slides)
```

### Link reference definitions

A definition of the form `[name]: URL` can be used only inside the region where it is written. It cannot be referenced from another page or column.

### Where elements start and end

Headings, lists, tables, block quotes, and code fences start at a line that has their shape and end at a line that does not have it. You do not need a blank line or a `.` line before or after them.

#### Start

An element starts at a line that has its shape, whatever the line before it is.

```markdown
The steps are as follows
2. A numbered list that starts from 2
3. The next item
```

```markdown
The result of the comparison
| th | th |
|---|---|
| td | td |
```

| Element | Starting line |
|---|---|
| Heading | A line that starts with `#` (1 to 6 of them) and a space |
| List | A line where `-`, `*`, `+`, or a number with `.` or `)`, is followed by a space |
| Table | A line that contains `\|`, when the next line has the form `\|---\|---\|` |
| Block quote | A line that starts with `>` |
| Code fence | A line that starts with three or more `` ` `` or `~` |

- A numbered list can start from any number
- Indented code blocks are not covered by this rule (write code in a fence)

#### End

A table, a block quote, or a list ends where a line that does not have its shape appears. That line becomes body text (a paragraph).

```markdown
| th | th |
|---|---|
| td | td |
This is body text
```

```markdown
> Quote 1
> Quote 2
This is body text
```

```markdown
- Item 1
- Item 2
This is body text
```

| Element | Line that ends it |
|---|---|
| Table | A line that does not contain `\|` |
| Block quote | A line that does not start with `>` |
| List | A line that does not start with a list marker and is not indented to the position of the item text |

- A heading ends in one line. A code fence ends at its closing fence
- To write body text that contains `\|` right after a table, put a `.` line in between (without it, the line becomes a table row)
- To make a list item span several lines, indent the continuation lines to the position of the item text

```markdown
- Item 1
  Continuation of item 1
- Item 2
This is body text
```

#### Differences from common Markdown

- Neither at the start nor at the end is empty space inserted around the element (to add space, put a `.` or `_` line in between)
- In common Markdown, a numbered list cannot be written right after a paragraph unless it starts from `1.`. In blank it can
- In common Markdown, every "This is body text" above becomes a continuation of the element before it (a table row, a continuation of the quote, a continuation of the list item). blank does not interpret it that way

### Outputting a special line as text

Putting `\` at the start of a line outputs a line with a special meaning as the text that is written.

| Written | Output |
|---|---|
| `\.` | `.` |
| `\_` | `_` |
| `\---` | `---` |
| `\# Not a heading` | `# Not a heading` |
| `\- Not a list` | `- Not a list` |
| `1\. Not a list` | `1. Not a list` |
| `\> Not a quote` | `> Not a quote` |
| `\<!-- 1 \| 1 -->` | `<!-- 1 \| 1 -->` |
| `\https://example.com/a.png` | The text of the URL ([Images](#images)) |

A `\` at the end of a line is a different rule and means joining with the next line ([Joining lines](#joining-lines)).

### Not supported

The following are not supported in the first version.

- Math (`$...$` and the like)
- Diagram syntax (Mermaid and the like). It is output as a code block, as written
- Footnotes

### Where writing differs from plain Markdown

Blank lines and `---` are separators, so Markdown that relies on them cannot be used.

- To separate one paragraph from another, put a `.` or `_` line in between
- A list with blank lines between items (a loose list) cannot be written
- Blank lines cannot be written inside raw HTML either (a blank line between `<div>` and `</div>` splits the page there)
- Write a horizontal rule with `***` or `___` (`---` is a separator)
- Write headings with `#` (the form that underlines with `---` cannot be used)

## Full example

```markdown
---
title: Introducing blank
---

<!-- title -->
# Introducing blank
Mitsui

## What is this
A tool that makes slides from Markdown
.
- You only write the manuscript
- **No style adjustment is needed**
- The output is one HTML file

## Two columns
<!-- 3 | 2 -->
| Syntax | Meaning |
|---|---|
| `.` | Spacer |
| `_` | Spacer |

In the right column you can also write
~~strikethrough~~ and *italic*

## Three columns
<!-- 1 | 1 | 1 -->

Left

Center

Right

## The end
![qr](https://example.com/blank)
```

This manuscript becomes five pages.

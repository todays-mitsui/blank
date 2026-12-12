# Changing the look of the slides

The look of the slides is decided by the `style.css` next to the manuscript. This document describes how to edit that `style.css`.

When you ask an LLM to edit it, give it this document together with `style.css`.

This document is a translation of [style.ja.md](./style.ja.md). If the two disagree, trust style.ja.md.

## Basics

- If there is no `style.css`, blank generates one on the first compile. It holds the default look
- Edit the values or add rules at the end, then compile again, and the look changes
- `style.css` is plain CSS. There is no syntax specific to blank
- A page is laid out at a fixed size, 1080px tall, and the whole page is scaled to fit the window. The width follows `aspect-ratio` (1920px for 16:9)
  - Write sizes in `px` or `em`, relative to this height of 1080px
- The styles that page navigation and the like depend on are built into blank. A mistake in `style.css` does not break them
- To go back to the default, delete `style.css` and compile again
- If there is a CSS file named after the manuscript (`article.css` for `article.md`), that manuscript uses it in place of `style.css`. Use it to change the look of one manuscript among those in the same place
  - `style.css` is not read then. Copy `style.css` and edit the copy

## Values you will often change

The values you will often change are gathered at the top of `style.css`.

| Property | Meaning |
|---|---|
| `--font-family` | The font of the body text |
| `--font-family-code` | The font of code |
| `--font-size` | The size of the body text. Headings and others are sized relative to it |
| `--color-text` | The color of text |
| `--color-background` | The color of the background |
| `--color-accent` | The color of emphasis (links, bold text, list markers) |
| `--color-muted` | The color of subdued text (block quotes, strikethrough, page number) |
| `--color-border` | The color of lines (tables, block quotes, horizontal rules) |
| `--color-code-background` | The background color of code |
| `--slide-padding` | The padding inside a page |
| `--column-gap` | The gap between columns |

Colors for `mode: light` go in `:root`, and colors for `mode: dark` go in `[data-mode="dark"]`.

## Examples

```css
/* Make italics an emphasis by color only */
em { color: crimson; font-style: normal; }

/* Widen the space between list items */
li { margin-block: 0.5em; }

/* Make the heading of a title page larger */
.slide.title h1 { font-size: 160px; }

/* Give a background color to pages with headings only */
.slide.heading-only { background: #0969da; color: #fff; }

/* Start the body right below the headings (centered vertically by default) */
.slide-body { justify-content: start; }

/* Make QR codes larger and remove the URL below them */
.qr-code { width: 480px; height: 480px; }
.qr-url { display: none; }

/* Remove the page number */
.page-number { display: none; }
```

The horizontal position of the body is changed with `justify-content` in the front matter, not in `style.css`.

## The structure of the HTML

```html
<html lang="ja" data-mode="light">
<body>
  <main class="deck">
    <!-- A page with headings and a body -->
    <section class="slide" id="1">
      <div class="slide-inner">
        <div class="slide-header">headings</div>
        <div class="slide-body"><div class="slide-content">body</div></div>
      </div>
    </section>
    <!-- A page with columns -->
    <section class="slide columns" id="2">
      <div class="slide-inner">
        <div class="slide-header">what comes before the column spec</div>
        <div class="slide-columns">
          <div class="column">...</div>
          <div class="column">...</div>
        </div>
      </div>
    </section>
  </main>
  <div class="page-number">2 / 12</div>
</body>
</html>
```

## Classes

| Class | Where it is put |
|---|---|
| `.slide` | Every page |
| `.slide.title` | A title page (a page with `<!-- title -->`) |
| `.slide.heading-only` | A page with headings only |
| `.slide.empty` | An empty page (a page with only `.` or `_`) |
| `.slide.columns` | A page with columns |
| `.slide-inner` | The whole content of a page |
| `.slide-header` | The part at the top of a page (the leading headings; on a page with columns, everything before the column spec) |
| `.slide-body` | The area of the body |
| `.slide-content` | The chunk of body text |
| `.slide-columns` | The container that lines up the columns |
| `.column` | Each column |
| `.image-only` | A body (`.slide-body`) or a column (`.column`) with images only |
| `.spacer` | The space made from a `.` or `_` line |
| `.qr` `.qr-code` `.qr-url` | A QR code as a whole, the image of the QR code, the URL below it |
| `.page-number` | The page number |

To give one page a different look, you can use the page number, which is the `id` of the page (`.slide[id="3"]`). Note that the numbers shift when you add or remove pages.

## What cannot be done

- The content of `style.css` is embedded in the HTML, but images and fonts referred to with `url()` are not. The same goes for `@import`
- There is no syntax in the manuscript for putting a class on a page or an element

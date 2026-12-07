package build

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"html"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/todays-mitsui/blank/internal/capture"
	"github.com/todays-mitsui/blank/internal/manuscript"
	"github.com/todays-mitsui/blank/internal/render"
)

// The size of the picture for og:image, the size most services expect.
const (
	ogWidth  = 1200
	ogHeight = 630
)

// embedWidth is the width of the frame that oEmbed offers.
const embedWidth = 640

// captured remembers the page each picture was taken from, so that --watch
// starts the browser only when the picture would change.
var captured = struct {
	sync.Mutex
	sum map[string][sha256.Size]byte
}{sum: map[string][sha256.Size]byte{}}

// share writes the files that describe the slides to other sites (the
// picture for og:image and the oEmbed response) next to the HTML at out, and
// returns what the HTML says about them. It returns nil without --url.
func share(opts Options, out string, pages []manuscript.Page, ropts render.Options, warn func(int, string), res *Result) (*render.Meta, error) {
	if opts.URL == "" {
		return nil, nil
	}
	page, err := url.Parse(opts.URL)
	if err != nil {
		return nil, fmt.Errorf("--url %s is not a URL: %v", opts.URL, err)
	}
	stem := strings.TrimSuffix(filepath.Base(out), filepath.Ext(out))
	// The files sit next to the HTML, on the disk and on the site.
	sibling := func(name string) string {
		return page.ResolveReference(&url.URL{Path: "./" + name}).String()
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return nil, err
	}

	meta := &render.Meta{URL: page.String()}
	fm := ropts.FrontMatter

	imageName := stem + ".og.png"
	imagePath := filepath.Join(filepath.Dir(out), imageName)
	if cover := coverPage(pages); cover == nil {
		warn(0, "no page to take the picture for og:image from; og:image is left out")
	} else if err := takePicture(out, imagePath, *cover, ropts, res); err != nil {
		warn(0, fmt.Sprintf("cannot take the picture for og:image (%v); og:image is left out", err))
	} else {
		meta.Image = sibling(imageName)
		meta.ImageWidth, meta.ImageHeight = ogWidth, ogHeight
	}

	// oEmbed: a static response that the HTML points to.
	embedHeight := embedWidth * fm.AspectH / fm.AspectW
	oembed := map[string]any{
		"version": "1.0",
		"type":    "rich",
		"title":   fm.Title,
		"width":   embedWidth,
		"height":  embedHeight,
		"html": fmt.Sprintf(`<iframe src="%s" width="%d" height="%d" title="%s" style="border: 0; max-width: 100%%; aspect-ratio: %d / %d;" allowfullscreen></iframe>`,
			html.EscapeString(meta.URL), embedWidth, embedHeight, html.EscapeString(fm.Title), fm.AspectW, fm.AspectH),
	}
	if meta.Image != "" {
		oembed["thumbnail_url"] = meta.Image
		oembed["thumbnail_width"] = ogWidth
		oembed["thumbnail_height"] = ogHeight
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(oembed); err != nil {
		return nil, err
	}
	oembedName := stem + ".oembed.json"
	oembedPath := filepath.Join(filepath.Dir(out), oembedName)
	if err := os.WriteFile(oembedPath, buf.Bytes(), 0o644); err != nil {
		return nil, err
	}
	res.Extra = append(res.Extra, oembedPath)
	meta.OEmbed = sibling(oembedName)

	return meta, nil
}

// coverPage returns the page that stands for the slides: the first title
// page, or the first page when there is none.
func coverPage(pages []manuscript.Page) *manuscript.Page {
	var first *manuscript.Page
	for i := range pages {
		pg := &pages[i]
		if pg.Ignore {
			continue
		}
		if pg.Title {
			return pg
		}
		if first == nil {
			first = pg
		}
	}
	return first
}

// takePicture renders cover alone and has a browser take its picture.
func takePicture(out, imagePath string, cover manuscript.Page, ropts render.Options, res *Result) error {
	ropts.Meta = nil
	ropts.Still = true
	// The warnings and the list of images come from the real compilation.
	ropts.Warn = func(string) {}
	if ropts.Images != nil {
		images := *ropts.Images
		images.Warn = func(string) {}
		ropts.Images = &images
	}
	doc, err := render.HTML([]manuscript.Page{cover}, ropts)
	if err != nil {
		return err
	}

	key := imagePath
	if abs, err := filepath.Abs(imagePath); err == nil {
		key = abs
	}
	sum := sha256.Sum256([]byte(doc))
	captured.Lock()
	same := captured.sum[key] == sum
	captured.Unlock()
	if same {
		if _, err := os.Stat(imagePath); err == nil {
			return nil
		}
	}

	// Next to the output, so that relative paths (--image-dir) still work.
	tmp, err := os.CreateTemp(filepath.Dir(out), ".blank-og-*.html")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.WriteString(doc)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}

	if err := capture.Screenshot(tmp.Name(), imagePath, ogWidth, ogHeight); err != nil {
		return err
	}
	captured.Lock()
	captured.sum[key] = sum
	captured.Unlock()
	res.Extra = append(res.Extra, imagePath)
	return nil
}

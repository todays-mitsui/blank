package render

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	qrcode "github.com/skip2/go-qrcode"
)

// EmbedWarnBytes is the total size of embedded images above which a warning
// suggests --image-dir.
const EmbedWarnBytes = 20 << 20

// Images resolves the images a manuscript refers to. Local files are either
// embedded as data URLs or copied into a directory next to the output.
type Images struct {
	// BaseDir is the directory of the manuscript.
	BaseDir string
	// Dir is the directory to copy images into; empty means embed.
	Dir string
	// Ref is the path of Dir as written in the HTML (relative to the output).
	Ref  string
	Warn func(string)

	// Files lists the local image files that were read.
	Files []string
	// Embedded is the total size in bytes of the embedded images.
	Embedded int64

	copied map[string]string // source path -> file name in Dir
	names  map[string]string // file name in Dir -> source path
}

var mimeTypes = map[string]string{
	".png":  "image/png",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".gif":  "image/gif",
	".svg":  "image/svg+xml",
	".webp": "image/webp",
	".avif": "image/avif",
	".bmp":  "image/bmp",
	".ico":  "image/x-icon",
}

func isRemote(dest string) bool {
	for _, p := range []string{"http://", "https://", "data:", "//"} {
		if strings.HasPrefix(dest, p) {
			return true
		}
	}
	return false
}

// Resolve returns the value of the src attribute for an image written as dest.
func (im *Images) Resolve(dest string) string {
	if dest == "" || isRemote(dest) {
		return dest
	}
	p := dest
	if i := strings.IndexAny(p, "?#"); i >= 0 {
		p = p[:i]
	}
	if u, err := url.PathUnescape(p); err == nil {
		p = u
	}
	p = filepath.FromSlash(p)
	if !filepath.IsAbs(p) {
		p = filepath.Join(im.BaseDir, p)
	}
	data, err := os.ReadFile(p)
	if err != nil {
		im.Warn("image not found: " + dest)
		return dest
	}
	im.addFile(p)

	if im.Dir == "" {
		mt := mimeTypes[strings.ToLower(filepath.Ext(p))]
		if mt == "" {
			mt = "application/octet-stream"
		}
		im.Embedded += int64(len(data))
		return "data:" + mt + ";base64," + base64.StdEncoding.EncodeToString(data)
	}

	name, err := im.copyFile(p, data)
	if err != nil {
		im.Warn(fmt.Sprintf("cannot copy image %s: %v", dest, err))
		return dest
	}
	return (&url.URL{Path: im.Ref + "/" + name}).EscapedPath()
}

func (im *Images) addFile(p string) {
	for _, f := range im.Files {
		if f == p {
			return
		}
	}
	im.Files = append(im.Files, p)
}

func (im *Images) copyFile(src string, data []byte) (string, error) {
	if im.copied == nil {
		im.copied = map[string]string{}
		im.names = map[string]string{}
	}
	if name, ok := im.copied[src]; ok {
		return name, nil
	}
	name := filepath.Base(src)
	if other, ok := im.names[name]; ok && other != src {
		sum := sha256.Sum256(data)
		ext := filepath.Ext(name)
		name = strings.TrimSuffix(name, ext) + "-" + hex.EncodeToString(sum[:4]) + ext
	}
	if err := os.MkdirAll(im.Dir, 0o755); err != nil {
		return "", err
	}
	target := filepath.Join(im.Dir, name)
	if old, err := os.ReadFile(target); err != nil || !bytes.Equal(old, data) {
		if err := os.WriteFile(target, data, 0o644); err != nil {
			return "", err
		}
	}
	im.copied[src] = name
	im.names[name] = src
	return name, nil
}

// qrSVG returns an inline SVG of the QR code for content. It is always black
// on white with a quiet zone, so that it stays readable in dark mode.
func qrSVG(content string) (string, error) {
	q, err := qrcode.New(content, qrcode.Medium)
	if err != nil {
		return "", err
	}
	bits := q.Bitmap()
	n := len(bits)
	var b strings.Builder
	fmt.Fprintf(&b, `<svg class="qr-code" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" shape-rendering="crispEdges" role="img" aria-label="QR code">`, n, n)
	fmt.Fprintf(&b, `<rect width="%d" height="%d" fill="#fff"/><path fill="#000" d="`, n, n)
	for y, row := range bits {
		for x := 0; x < len(row); x++ {
			if !row[x] {
				continue
			}
			start := x
			for x < len(row) && row[x] {
				x++
			}
			fmt.Fprintf(&b, "M%d %dh%dv1h-%dz", start, y, x-start, x-start)
		}
	}
	b.WriteString(`"/></svg>`)
	return b.String(), nil
}

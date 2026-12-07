// Package capture takes a picture of an HTML file with a headless browser.
package capture

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// ErrNoBrowser is returned when no browser that can take the picture is found.
var ErrNoBrowser = errors.New("no Chrome, Chromium or Edge found (set CHROME_PATH to the browser)")

const timeout = 30 * time.Second

// names are the commands looked up in PATH.
var names = []string{
	"google-chrome", "google-chrome-stable", "chromium", "chromium-browser",
	"chrome", "microsoft-edge", "microsoft-edge-stable", "msedge",
}

// Browser returns the path of the browser to use. CHROME_PATH decides it
// when set; a CHROME_PATH that does not work is an error, not a reason to
// look elsewhere.
func Browser() (string, error) {
	if p := os.Getenv("CHROME_PATH"); p != "" {
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
		if found, err := exec.LookPath(p); err == nil {
			return found, nil
		}
		return "", fmt.Errorf("CHROME_PATH %s is not a browser that can be run", p)
	}
	for _, n := range names {
		if p, err := exec.LookPath(n); err == nil {
			return p, nil
		}
	}
	for _, p := range installed() {
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	return "", ErrNoBrowser
}

// installed lists where the browsers are installed outside PATH.
func installed() []string {
	switch runtime.GOOS {
	case "darwin":
		apps := []string{
			"Google Chrome.app/Contents/MacOS/Google Chrome",
			"Chromium.app/Contents/MacOS/Chromium",
			"Microsoft Edge.app/Contents/MacOS/Microsoft Edge",
		}
		roots := []string{"/Applications"}
		if home, err := os.UserHomeDir(); err == nil {
			roots = append(roots, filepath.Join(home, "Applications"))
		}
		var out []string
		for _, app := range apps {
			for _, root := range roots {
				out = append(out, filepath.Join(root, app))
			}
		}
		return out
	case "windows":
		apps := []string{
			`Google\Chrome\Application\chrome.exe`,
			`Chromium\Application\chrome.exe`,
			`Microsoft\Edge\Application\msedge.exe`,
		}
		var out []string
		for _, app := range apps {
			for _, env := range []string{"ProgramFiles", "ProgramFiles(x86)", "LocalAppData"} {
				if root := os.Getenv(env); root != "" {
					out = append(out, filepath.Join(root, app))
				}
			}
		}
		return out
	}
	return nil
}

// Screenshot writes a PNG of the HTML file at htmlPath, shown in a window of
// width x height pixels, to pngPath.
func Screenshot(htmlPath, pngPath string, width, height int) error {
	browser, err := Browser()
	if err != nil {
		return err
	}
	src, err := filepath.Abs(htmlPath)
	if err != nil {
		return err
	}
	dst, err := filepath.Abs(pngPath)
	if err != nil {
		return err
	}

	// A profile of its own keeps the browser from handing the work to one
	// that is already running.
	profile, err := os.MkdirTemp("", "blank-browser-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(profile)

	// The picture goes to a temporary file first, so that a failure leaves
	// the previous picture as it was.
	tmp := filepath.Join(profile, "shot.png")

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	args := flags(runtime.GOOS, os.Geteuid() == 0)
	args = append(args,
		"--user-data-dir="+profile,
		fmt.Sprintf("--window-size=%d,%d", width, height),
		"--screenshot="+tmp,
		fileURL(src),
	)
	out, err := exec.CommandContext(ctx, browser, args...).CombinedOutput()
	if ctx.Err() != nil {
		return fmt.Errorf("the browser did not finish in %s", timeout)
	}
	fi, statErr := os.Stat(tmp)
	if statErr != nil || fi.Size() == 0 {
		if err != nil {
			return fmt.Errorf("%s failed: %v%s", filepath.Base(browser), err, lastLine(out))
		}
		return fmt.Errorf("%s wrote no picture%s", filepath.Base(browser), lastLine(out))
	}

	data, err := os.ReadFile(tmp)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0o644)
}

// flags returns the flags that do not depend on the picture.
func flags(goos string, root bool) []string {
	f := []string{
		"--headless",
		"--disable-gpu",
		"--hide-scrollbars",
		"--no-first-run",
		"--no-default-browser-check",
		"--force-device-scale-factor=1",
		"--virtual-time-budget=5000",
	}
	if goos == "linux" {
		// Containers give /dev/shm too little room for the browser.
		f = append(f, "--disable-dev-shm-usage")
	}
	if root && goos != "windows" {
		// The browser refuses to start as root with its sandbox, which is
		// how containers in CI run it. The page it opens is the one blank
		// has just written.
		f = append(f, "--no-sandbox")
	}
	return f
}

func fileURL(abs string) string {
	p := filepath.ToSlash(abs)
	if !strings.HasPrefix(p, "/") {
		p = "/" + p // C:/dir/file on Windows
	}
	return (&url.URL{Scheme: "file", Path: p}).String()
}

func lastLine(out []byte) string {
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if l := strings.TrimSpace(lines[len(lines)-1]); l != "" {
		return ": " + l
	}
	return ""
}

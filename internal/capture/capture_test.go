package capture

import (
	"slices"
	"testing"
)

func TestFlags(t *testing.T) {
	for _, tc := range []struct {
		goos      string
		root      bool
		noSandbox bool
		noShm     bool
	}{
		{"darwin", false, false, false},
		{"darwin", true, true, false},
		{"linux", false, false, true},
		{"linux", true, true, true},
		{"windows", false, false, false},
	} {
		f := flags(tc.goos, tc.root)
		if got := slices.Contains(f, "--no-sandbox"); got != tc.noSandbox {
			t.Errorf("%s root=%v: --no-sandbox = %v", tc.goos, tc.root, got)
		}
		if got := slices.Contains(f, "--disable-dev-shm-usage"); got != tc.noShm {
			t.Errorf("%s root=%v: --disable-dev-shm-usage = %v", tc.goos, tc.root, got)
		}
	}
}

func TestFileURL(t *testing.T) {
	for in, want := range map[string]string{
		"/tmp/a b/c.html": "file:///tmp/a%20b/c.html",
		"C:/dir/c.html":   "file:///C:/dir/c.html",
	} {
		if got := fileURL(in); got != want {
			t.Errorf("fileURL(%q) = %q, want %q", in, got, want)
		}
	}
}

//go:build e2e

package e2e_test

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

var fontFiles = []string{"PoiretOne-Regular.ttf", "JosefinSans.ttf", "JetBrainsMono.ttf"}

const fontLink = `document.querySelector('link[href="css/fonts.css"]')`

// resources are the URLs the page has loaded.
const resources = `performance.getEntriesByType('resource').map((r) => r.name)`

// visit opens every screen, types a text and checks that nothing left the app.
func visit(t *testing.T, b *browser, a *app) {
	t.Helper()
	b.call("Page.navigate", map[string]any{"url": a.url}, nil)
	b.loaded()
	b.ownText("Fonts", "Type {this} now.")
	b.practising("Fonts")
	b.typeText("Type {this} now.")
	b.saved()
	b.progressPage()
	b.dots(1)
	for _, url := range b.list(resources) {
		if !strings.HasPrefix(url, a.url+"/") {
			t.Errorf("request outside the app: %s", url)
		}
	}
}

func TestRepositoryFonts(t *testing.T) {
	for _, name := range fontFiles {
		if _, err := os.Stat(filepath.Join("../web/fonts", name)); err == nil {
			t.Skip("the fonts were fetched; TestEmbeddedFonts covers loading them")
		}
	}
	b := newPracticeBrowser(t)
	a := start(t, t.TempDir())
	visit(t, b, a)
	b.check(`!`+fontLink, "no font style sheet")
	if got := b.list(resources); slices.ContainsFunc(got, func(u string) bool {
		return strings.HasSuffix(u, ".ttf") || strings.HasSuffix(u, "fonts.css")
	}) {
		t.Errorf("missing fonts are requested: %v", got)
	}
	b.noErrors()
}

// TestEmbeddedFonts builds a copy of the sources with stand-in font files. No
// font is ever added to the repository.
func TestEmbeddedFonts(t *testing.T) {
	var standIn []byte
	_ = filepath.WalkDir("/usr/share/fonts", func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(path, "-Regular.ttf") {
			if standIn, err = os.ReadFile(path); err == nil {
				return fs.SkipAll
			}
		}
		return nil
	})
	if standIn == nil {
		t.Skip("no TTF font on this system")
	}
	src := t.TempDir()
	for _, dir := range []string{"cmd", "internal", "web"} {
		if err := os.CopyFS(filepath.Join(src, dir), os.DirFS(filepath.Join("..", dir))); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"go.mod", "go.sum"} {
		content, err := os.ReadFile(filepath.Join("..", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(src, name), content, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range fontFiles {
		if err := os.WriteFile(filepath.Join(src, "web/fonts", name), standIn, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	withFonts := filepath.Join(src, "dont-panic-type")
	build := exec.Command("go", "build", "-trimpath", "-o", withFonts, "./cmd/dont-panic-type")
	build.Dir = src
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	defer func(old string) { binary = old }(binary)
	binary = withFonts

	b := newPracticeBrowser(t)
	a := start(t, t.TempDir())
	for _, name := range fontFiles {
		res := a.send(t, "GET", "/fonts/"+name, "", "", "")
		if res.status != 200 || res.header.Get("Content-Type") != "font/ttf" || !bytes.Equal([]byte(res.body), standIn) {
			t.Errorf("%s: status %d, type %q", name, res.status, res.header.Get("Content-Type"))
		}
	}
	visit(t, b, a)
	b.wait(fontLink)
	for _, family := range []string{"Poiret One", "Josefin Sans", "JetBrains Mono"} {
		b.wait(fmt.Sprintf(`[...document.fonts].some((f) => f.family.replaceAll('"', '') === %q && f.status === 'loaded')`, family))
	}
	b.noErrors()
}

// fakeCurl writes a file where curl would, or fails on the URL holding $FAIL.
const fakeCurl = `#!/bin/sh
while [ $# -gt 1 ]; do
	[ "$1" = -o ] && out=$2
	shift
done
echo "$1" >>"$URLS"
case "$1" in *"${FAIL:-never}"*) exit 22 ;; esac
echo "$1" >"$out"
`

// TestFetchFonts runs a copy of scripts/fetch-fonts.sh with a fake curl.
func TestFetchFonts(t *testing.T) {
	script, err := os.ReadFile("../scripts/fetch-fonts.sh")
	if err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat("../scripts/fetch-fonts.sh"); err != nil || info.Mode()&0o100 == 0 {
		t.Errorf("the script is not executable: %v", err)
	}
	for _, tt := range []struct {
		name, fail string
		files      []string
	}{
		{"all downloads work", "", []string{"JetBrainsMono.ttf", "JosefinSans.ttf", "OFL-JetBrainsMono.txt",
			"OFL-JosefinSans.txt", "OFL-PoiretOne.txt", "PoiretOne-Regular.ttf", "README.txt"}},
		{"the last download fails", "jetbrainsmono/OFL", []string{"README.txt"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			root, bin, tmp := t.TempDir(), t.TempDir(), t.TempDir()
			dest := filepath.Join(root, "web/fonts")
			for _, dir := range []string{dest, filepath.Join(root, "scripts")} {
				if err := os.MkdirAll(dir, 0o700); err != nil {
					t.Fatal(err)
				}
			}
			for path, content := range map[string][]byte{
				filepath.Join(dest, "README.txt"):             []byte("readme"),
				filepath.Join(root, "scripts/fetch-fonts.sh"): script,
				filepath.Join(bin, "curl"):                    []byte(fakeCurl),
			} {
				if err := os.WriteFile(path, content, 0o700); err != nil {
					t.Fatal(err)
				}
			}
			urls := filepath.Join(bin, "urls")
			cmd := exec.Command("bash", filepath.Join(root, "scripts/fetch-fonts.sh"))
			cmd.Env = append(os.Environ(), "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"),
				"TMPDIR="+tmp, "URLS="+urls, "FAIL="+tt.fail)
			out, err := cmd.CombinedOutput()
			if (err != nil) != (tt.fail != "") {
				t.Fatalf("err = %v: %s", err, out)
			}
			var got []string
			entries, _ := os.ReadDir(dest)
			for _, e := range entries {
				got = append(got, e.Name())
			}
			if !slices.Equal(got, tt.files) {
				t.Errorf("web/fonts = %v, want %v", got, tt.files)
			}
			if left, _ := os.ReadDir(tmp); len(left) != 0 {
				t.Errorf("temporary files left: %v", left)
			}
			log, _ := os.ReadFile(urls)
			for _, url := range strings.Fields(string(log)) {
				if !strings.HasPrefix(url, "https://raw.githubusercontent.com/google/fonts/main/ofl/") {
					t.Errorf("unexpected URL %s", url)
				}
			}
			if n := len(strings.Fields(string(log))); n != 6 {
				t.Errorf("%d downloads, want 6:\n%s", n, log)
			}
		})
	}
}

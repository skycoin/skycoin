package commands

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/skycoin/skycoin/src/explorerui"
)

func fileWrite(t *testing.T, dir, name, content string) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// TestUIFilesFolder rebrands the explorer with a --files-folder holding a
// logo, search.xml, brand.json and one English string, and checks that those
// are served and every other file and string falls back to the embedded one.
func TestUIFilesFolder(t *testing.T) {
	dir := t.TempDir()
	fileWrite(t, dir, "static/img/logo.svg", `<svg id="fibercoin-logo"/>`)
	fileWrite(t, dir, "search.xml", `<OpenSearchDescription><ShortName>Fibercoin Explorer</ShortName></OpenSearchDescription>`)
	fileWrite(t, dir, "brand.json", `{"name": "Fibercoin", "home": "https://fiber.example/", "telegram": "", "contact": "hello@fiber.example",
		"menu": [{"name": "Wallet", "href": "https://fiber.example/wallet"}]}`)
	fileWrite(t, dir, "i18n/en.json", `{"blocks.blocksTitle": "Fiber blocks"}`)

	// A link out of the folder is not served, os.Root keeps reads inside it.
	outside := t.TempDir()
	fileWrite(t, outside, "secret.txt", "secret")
	if err := os.Symlink(filepath.Join(outside, "secret.txt"), filepath.Join(dir, "static", "secret.txt")); err != nil {
		t.Fatal(err)
	}

	site, root, err := uiSiteLoad(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { root.Close() }) //nolint:errcheck,gosec // Windows cannot remove the folder while it is open
	node := nodeStubServe(t)
	mux := http.NewServeMux()
	uiRoutesAdd(mux.Handle, explorerui.Handler(explorerui.NewClient(node.URL+"/"), explorerui.Options{Site: site}))
	srv := httptest.NewServer(mux)
	defer srv.Close()

	get := func(path string) (int, string) {
		t.Helper()
		resp, err := http.Get(srv.URL + path) //nolint:gosec // the test server's own URL
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close() //nolint:errcheck
		b, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatal(err)
		}
		return resp.StatusCode, string(b)
	}

	code, page := get("/app/blocks/1")
	if code != http.StatusOK {
		t.Fatalf("/app/blocks/1: %d", code)
	}
	for _, s := range []string{
		`alt="Fibercoin"`, `href="https://fiber.example/"`, `>Fiber blocks<`, `href="https://fiber.example/wallet"`,
		`mailto:hello@fiber.example`, `href="https://github.com/skycoin/skycoin"`, `© skycoin.com`,
		// An English string the override leaves out.
		`placeholder="Address, block hash or number, or transaction ID"`,
	} {
		if !strings.Contains(page, s) {
			t.Errorf("the page lacks %s", s)
		}
	}
	for _, s := range []string{"t.me/Skycoin", `alt="Skycoin"`, "www.skycoin.com/downloads"} {
		if strings.Contains(page, s) {
			t.Errorf("the page still has %s", s)
		}
	}

	src := func(name string) string {
		m := regexp.MustCompile(`"(static/` + regexp.QuoteMeta(name) + `\?v=[^"]*)"`).FindStringSubmatch(page)
		if m == nil {
			t.Fatalf("the page does not load %s", name)
		}
		return "/" + m[1]
	}
	if code, body := get(src("img/logo.svg")); code != http.StatusOK || body != `<svg id="fibercoin-logo"/>` {
		t.Errorf("logo: %d %q, want the folder's logo", code, body)
	}
	if code, body := get(src("explorer.css")); code != http.StatusOK || !strings.Contains(body, "{") {
		t.Errorf("explorer.css: %d, want the embedded stylesheet", code)
	}
	if code, body := get("/search.xml"); code != http.StatusOK || !strings.Contains(body, "Fibercoin Explorer") {
		t.Errorf("search.xml: %d %q, want the folder's", code, body)
	}
	if code, _ := get("/favicon.ico"); code != http.StatusOK {
		t.Errorf("favicon.ico: %d, want the embedded one", code)
	}
	if code, body := get("/static/secret.txt"); code == http.StatusOK || strings.Contains(body, "secret") {
		t.Errorf("a link out of the folder was served: %d %q", code, body)
	}
}

// TestUIFilesFolderErrors checks that a folder the explorer cannot use stops
// it at startup.
func TestUIFilesFolderErrors(t *testing.T) {
	for name, files := range map[string]map[string]string{
		"missing":           nil,
		"brand not json":    {"brand.json": `{"name":`},
		"brand unknown key": {"brand.json": `{"title": "Fibercoin"}`},
		"translation wrong": {"i18n/es.json": `["not", "an", "object"]`},
	} {
		dir := filepath.Join(t.TempDir(), "files")
		for f, content := range files {
			fileWrite(t, dir, f, content)
		}
		if _, _, err := uiSiteLoad(dir); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	if site, root, err := uiSiteLoad(""); site != nil || root != nil || err != nil {
		t.Errorf("no folder: %v %v, want the embedded site", site, err)
	}
}

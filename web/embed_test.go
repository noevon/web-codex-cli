package web

import (
	"net/http"
	"net/http/httptest"
	"path"
	"regexp"
	"strings"
	"testing"
)

// Follow the same static references used by index.html, CSS and ES modules.
// A file on disk but absent from go:embed must fail this check as well.
func TestEmbeddedClient(t *testing.T) {
	refs := regexp.MustCompile(`(?:src="|href="|url\(["']?|from ['"]|import ['"])([/\.][^"') ]+)`)
	handler := Handler()
	seen := map[string]bool{}
	pending := []string{"/"}
	for len(pending) > 0 {
		name := pending[0]
		pending = pending[1:]
		if seen[name] {
			continue
		}
		seen[name] = true
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, name, nil))
		if w.Code != http.StatusOK || w.Body.Len() == 0 {
			t.Errorf("missing resource %s, HTTP %d", name, w.Code)
			continue
		}
		for _, ref := range refs.FindAllStringSubmatch(w.Body.String(), -1) {
			next := ref[1]
			if !strings.HasPrefix(next, "/") {
				next = path.Join(path.Dir(name), next)
			}
			pending = append(pending, next)
		}
	}
	if !seen["/js/app.mjs"] || !seen["/css/base.css"] || !seen["/assets/night.svg"] {
		t.Errorf("incomplete browser entry points: %v", seen)
	}
}

func TestNonPublicFiles(t *testing.T) {
	handler := Handler()
	for _, name := range []string{"/embed.go", "/embed_test.go", "/go.mod", "/tests/screen.test.mjs"} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, name, nil))
		if w.Code != http.StatusNotFound {
			t.Errorf("unexpected public file %s: %d", name, w.Code)
		}
	}
}

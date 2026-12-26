package httpapi

import (
	"bytes"
	"embed"
	"html"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"time"
)

// webuiFS holds the Vite output of web/. The output is not tracked; a fresh
// checkout holds only webui/.keep, so the embed pattern always matches and a Go
// build never needs node. web/public/.keep is copied back by every Vite build
// so emptyOutDir cannot delete the placeholder.
//
//go:embed all:webui
var webuiFS embed.FS

// uiNotBuilt is the answer at / when only the placeholder is embedded. It
// names the fix, because the binary is otherwise healthy.
const uiNotBuilt = "ui not built: this binary embeds only the placeholder; build it with `make build`"

// noCache is the files outside assets/ a browser must check on every use: the
// service worker (web/public/sw.js) and the web app manifest. Nothing else.
var noCache = map[string]bool{"sw.js": true, "manifest.webmanifest": true}

func (s *Server) uiFS() fs.FS {
	if s.ui != nil {
		return s.ui
	}
	sub, err := fs.Sub(webuiFS, "webui")
	if err != nil {
		// fs.Sub only fails on an invalid path, and "webui" is a constant.
		panic(err)
	}
	return sub
}

// handleUI serves a static file when one exists at the path, and otherwise the
// SPA shell, so a deep link or a refresh on a client route is not a 404. An
// unmatched path under APIPrefix gets a JSON 404 instead: a client expecting
// JSON must not be handed HTML.
func (s *Server) handleUI(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == APIPrefix || strings.HasPrefix(r.URL.Path, APIPrefix+"/") {
		w.Header().Set("Content-Type", "application/problem+json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"title":"Not Found","status":404,"detail":"no such endpoint"}`))
		return
	}

	ui := s.uiFS()
	name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
	if name != "" && name != "index.html" {
		if st, err := fs.Stat(ui, name); err == nil && !st.IsDir() {
			// Vite content-hashes everything under assets/, so it can be
			// cached forever; a new build has new names.
			if strings.HasPrefix(name, "assets/") {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			}
			// The phone notices worker and the manifest keep their names
			// across builds, so a phone asks again before it uses a copy.
			if noCache[name] {
				w.Header().Set("Cache-Control", "no-cache")
			}
			// name is path.Clean of an absolute URL path, so it carries no
			// "..", and ui is an fs.FS, which refuses any path outside its
			// root regardless (fs.ValidPath).
			http.ServeFileFS(w, r, ui, name) //nolint:gosec // G703: cleaned path into an fs.FS, see above
			return
		}
	}

	shell, err := fs.ReadFile(ui, "index.html")
	if err != nil {
		http.Error(w, uiNotBuilt, http.StatusInternalServerError)
		return
	}
	shell = stampVersion(shell, s.version)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	// The shell is never cached: a cached shell keeps loading the previous
	// build's bundles after a deploy.
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeContent(w, r, "index.html", time.Time{}, bytes.NewReader(shell))
}

// stampVersion writes the build's version into the shell's head, so a page
// knows which build it is from the moment it loads, before the events stream
// says which one the server runs. A shell with no head is left as it is.
func stampVersion(shell []byte, version string) []byte {
	head := []byte("<head>")
	at := bytes.Index(shell, head)
	if at < 0 || version == "" {
		return shell
	}
	meta := `<meta name="app-version" content="` + html.EscapeString(version) + `" />`
	at += len(head)
	out := make([]byte, 0, len(shell)+len(meta))
	out = append(out, shell[:at]...)
	out = append(out, meta...)
	return append(out, shell[at:]...)
}

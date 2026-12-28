package httpapi

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"errors"
	"html"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strconv"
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
// SPA shell, so a deep link or a refresh on a client route is not a 404. A
// path under APIPrefix never reaches it: nothingHere answers what nothing else
// does there, so a client expecting JSON is not handed HTML.
func (s *Server) handleUI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	ui := s.uiFS()
	name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
	if name != "" && name != "index.html" {
		if st, err := fs.Stat(ui, name); err == nil && !st.IsDir() {
			s.serveStatic(w, r, ui, name)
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
	w.Header().Add("Vary", "Accept-Encoding")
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

// encodings are the precompressed variants the build writes beside a text
// file (web/vite.config.ts), best first.
var encodings = []struct{ token, ext string }{{"br", ".br"}, {"gzip", ".gz"}}

// acceptsEncoding reports whether the Accept-Encoding header allows token: it
// is listed with a q above 0, or not listed and "*" has one.
func acceptsEncoding(header, token string) bool {
	star, listed, ok := false, false, false
	for _, part := range strings.Split(header, ",") {
		name, params, _ := strings.Cut(strings.TrimSpace(part), ";")
		name = strings.ToLower(strings.TrimSpace(name))
		q := 1.0
		if v, found := strings.CutPrefix(strings.ReplaceAll(params, " ", ""), "q="); found {
			if f, err := strconv.ParseFloat(v, 64); err == nil {
				q = f
			}
		}
		switch name {
		case token:
			listed, ok = true, q > 0
		case "*":
			star = q > 0
		}
	}
	if listed {
		return ok
	}
	return star
}

// serveStatic answers a file of the bundle: the br or gzip variant the request
// asks for when the build made one, else the file itself. A range request gets
// the file itself, so a range always means bytes of what the client names. The
// files under assets/ carry a content hash in their names and are cached
// forever; every other file is checked again before each use (the worker and
// the manifest keep their names across builds, so a phone asks again).
func (s *Server) serveStatic(w http.ResponseWriter, r *http.Request, ui fs.FS, name string) {
	h := w.Header()
	h.Add("Vary", "Accept-Encoding")
	if strings.HasPrefix(name, "assets/") {
		h.Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		h.Set("Cache-Control", "no-cache")
	}

	file, token := name, ""
	if r.Header.Get("Range") == "" {
		for _, e := range encodings {
			if !acceptsEncoding(r.Header.Get("Accept-Encoding"), e.token) {
				continue
			}
			if st, err := fs.Stat(ui, name+e.ext); err == nil && !st.IsDir() {
				file, token = name+e.ext, e.token
				break
			}
		}
	}
	// name is path.Clean of an absolute URL path, so it carries no "..", and
	// ui is an fs.FS, which refuses any path outside its root regardless.
	f, err := ui.Open(file)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer func() { _ = f.Close() }()
	rs, ok := f.(io.ReadSeeker)
	if !ok {
		data, err := io.ReadAll(f)
		if err != nil {
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
		rs = bytes.NewReader(data)
	}
	// The type never comes from the variant's bytes: a sniffed .gz would be
	// application/x-gzip, which nosniff turns into a broken manifest.
	ct, err := typeOf(ui, name)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	h.Set("Content-Type", ct)
	if token != "" {
		h.Set("Content-Encoding", token)
	}
	tag, err := etagOf(rs, token)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	h.Set("ETag", tag)
	// ServeContent leaves the length out when Content-Encoding is set, but a
	// screen showing progress needs the size of what is on the wire.
	size, err := rs.Seek(0, io.SeekEnd)
	if err == nil {
		_, err = rs.Seek(0, io.SeekStart)
	}
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	h.Set("Content-Length", strconv.FormatInt(size, 10))
	http.ServeContent(w, r, name, time.Time{}, rs)
}

// etagOf is a strong tag from the bytes served, with the encoding in it so
// each variant has its own. It leaves rs at the start.
func etagOf(rs io.ReadSeeker, token string) (string, error) {
	sum := sha256.New()
	if _, err := io.Copy(sum, rs); err != nil {
		return "", err
	}
	if _, err := rs.Seek(0, io.SeekStart); err != nil {
		return "", err
	}
	tag := hex.EncodeToString(sum.Sum(nil))[:24]
	if token != "" {
		tag += "-" + token
	}
	return `"` + tag + `"`, nil
}

// types are the extensions the build compresses, so a type never depends on
// the machine's mime table.
var types = map[string]string{
	".js":          "text/javascript; charset=utf-8",
	".css":         "text/css; charset=utf-8",
	".svg":         "image/svg+xml",
	".json":        "application/json",
	".map":         "application/json",
	".webmanifest": "application/manifest+json",
	".txt":         "text/plain; charset=utf-8",
}

// typeOf is the content type of the file at name: the table, then Go's mime
// types, then a sniff of the file's own first 512 bytes (never a variant's).
func typeOf(ui fs.FS, name string) (string, error) {
	ext := strings.ToLower(path.Ext(name))
	if ct, ok := types[ext]; ok {
		return ct, nil
	}
	if ct := mime.TypeByExtension(ext); ct != "" {
		return ct, nil
	}
	f, err := ui.Open(name)
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	head := make([]byte, 512)
	n, err := io.ReadFull(f, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return "", err
	}
	return http.DetectContentType(head[:n]), nil
}

package apitest

import (
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TestNoTestSendsOnTheDefaultTransport holds every test that runs a test
// server to the server's own client. Each test server's Close drops the
// default transport's idle connections, so a request another parallel test
// had just started on one failed with "CloseIdleConnections called".
// composesmoke is left out: it talks to a stack Compose runs, and starts no
// test server.
func TestNoTestSendsOnTheDefaultTransport(t *testing.T) {
	t.Parallel()
	root := filepath.Join("..", "..")
	var found []string
	for _, dir := range []string{"internal", "cmd"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() && d.Name() == "composesmoke" {
				return filepath.SkipDir
			}
			if d.IsDir() || !strings.HasSuffix(path, "_test.go") || d.Name() == "transport_test.go" {
				return nil
			}
			src, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			for i, line := range strings.Split(string(src), "\n") {
				if strings.HasPrefix(strings.TrimSpace(line), "//") {
					continue
				}
				for _, bad := range []string{"http.DefaultClient", "http.DefaultTransport", "http.Get(", "http.Post(", "http.Head("} {
					if strings.Contains(line, bad) {
						found = append(found, filepath.ToSlash(path)+":"+strconv.Itoa(i+1)+": "+bad)
					}
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range found {
		t.Errorf("%s: send with the Client's HTTP() instead", f)
	}
}

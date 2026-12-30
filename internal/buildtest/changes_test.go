package buildtest

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// filter runs .github/ci-changes.sh on the paths, as CI's changes job does,
// and returns its key=value lines.
func filter(t *testing.T, paths []string, args ...string) map[string]string {
	t.Helper()
	cmd := exec.Command("bash", append([]string{filepath.Join(repoRoot(t), ".github", "ci-changes.sh")}, args...)...)
	var in string
	for _, p := range paths {
		in += p + "\x00"
	}
	cmd.Stdin = strings.NewReader(in)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("ci-changes.sh: %v", err)
	}
	got := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		k, v, ok := strings.Cut(line, "=")
		if !ok || !regexp.MustCompile(`^(go_test|web_test|e2e|image|reason)$`).MatchString(k) {
			t.Fatalf("ci-changes.sh printed %q", line)
		}
		if _, twice := got[k]; twice {
			t.Fatalf("ci-changes.sh printed %s twice:\n%s", k, out)
		}
		got[k] = v
	}
	return got
}

// jobsOn is the heavy jobs a filter result turns on, in a fixed order.
func jobsOn(got map[string]string) string {
	var on []string
	for _, k := range []string{"go_test", "web_test", "e2e", "image"} {
		switch got[k] {
		case "true":
			on = append(on, k)
		case "false":
		default:
			return fmt.Sprintf("%s is %q", k, got[k])
		}
	}
	if len(on) == 0 {
		return "none"
	}
	return strings.Join(on, " ")
}

// The filter is an allow list: a path is one side or a doc only when it is
// provably so, and anything else turns every job on.
func TestCIChangesPicksTheJobs(t *testing.T) {
	t.Parallel()
	const all = "go_test web_test e2e image"
	many := func(n int) []string {
		p := make([]string, 0, n)
		for i := range n {
			p = append(p, fmt.Sprintf("web/src/modules/tasks/f%d.tsx", i))
		}
		return p
	}
	tests := []struct {
		name  string
		paths []string
		want  string
	}{
		{"a web component", []string{"web/src/modules/tasks/TaskTile.tsx"}, "web_test e2e image"},
		{"a browser test", []string{"web/e2e/wall.spec.ts"}, "web_test e2e image"},
		{"web index.html", []string{"web/index.html"}, "web_test e2e image"},
		{"a Go file", []string{"internal/tasks/service.go"}, "go_test e2e image"},
		{"a Go test and go.sum", []string{"internal/tasks/service_test.go", "go.sum"}, "go_test e2e image"},
		{"cmd", []string{"cmd/homedashboard/main.go"}, "go_test e2e image"},
		{"a doc beside Go code is Go", []string{"internal/money/README.md"}, "go_test e2e image"},
		{"docs only", []string{"docs/ship.md", "README.md", "CHANGELOG.md"}, "none"},
		{"docs and web", []string{"docs/widgets.md", "web/src/app/NotFound.tsx"}, "web_test e2e image"},
		{"the web route a Go test reads", []string{"web/src/app/App.tsx"}, all},
		{"both sides", []string{"internal/tasks/service.go", "web/src/modules/tasks/TaskTile.tsx"}, all},
		{"a rename from web to internal", []string{"web/src/modules/tasks/sum.ts", "internal/tasks/sum.go"}, all},
		{"a deleted Go file is its path", []string{"internal/old/gone.go"}, "go_test e2e image"},
		{"a path with a space", []string{"web/src/modules/tasks/a b.tsx"}, "web_test e2e image"},
		// Read or checked across the line.
		{"wire.ts", []string{"web/src/lib/wire.ts"}, all},
		{"routes.ts", []string{"web/src/lib/routes.ts"}, all},
		{"anything in web/src/lib", []string{"web/src/lib/api.ts"}, all},
		{"web test helpers", []string{"web/src/test/stubApi.ts"}, all},
		{"a module manifest", []string{"web/src/modules/tasks/module.ts"}, all},
		{"the theme presets", []string{"web/src/shared/ds/theme/presets.ts"}, all},
		{"the catalogue", []string{"docs/catalogue.json"}, all},
		{"the API document", []string{"api/openapi.json"}, all},
		{"shared test data", []string{"internal/quantity/testdata/cases.json"}, all},
		{"the embed directory", []string{"internal/httpapi/webui/.keep"}, all},
		{"a doc and the catalogue", []string{"docs/ship.md", "docs/catalogue.json"}, all},
		// Config, build and CI.
		{"Makefile", []string{"Makefile"}, all},
		{"the workflow", []string{".github/workflows/ci.yml"}, all},
		{"this filter", []string{".github/ci-changes.sh"}, all},
		{"a doc under .github", []string{".github/pull_request_template.md"}, all},
		{"compose.yaml", []string{"compose.yaml"}, all},
		{"Dockerfile", []string{"Dockerfile"}, all},
		{".dockerignore", []string{".dockerignore"}, all},
		{"golangci config", []string{".golangci.yml"}, all},
		{"tygo config", []string{"tygo.yaml"}, all},
		{"the deploy stack", []string{"deploy/compose.yml"}, all},
		{"a doc under deploy", []string{"deploy/README.md"}, all},
		{"a service build under deploy", []string{"deploy/hear/Dockerfile"}, all},
		{"another service build under deploy", []string{"deploy/read/Dockerfile"}, all},
		{"package.json", []string{"web/package.json"}, all},
		{"yarn.lock", []string{"web/yarn.lock"}, all},
		{"tsconfig", []string{"web/tsconfig.json"}, all},
		{"vite config", []string{"web/vite.config.ts"}, all},
		{"vitest config", []string{"web/vitest.config.ts"}, all},
		{"eslint config", []string{"web/eslint.config.js"}, all},
		{"a doc in web outside src", []string{"web/README.md"}, all},
		{"an unknown file", []string{"notes.txt"}, all},
		{"a web change and config", []string{"web/src/app/App.tsx", "Makefile"}, all},
		// Edges.
		{"a newline in a path", []string{"docs/a\ngo_test=false\nweb_test=false\ne2e=false\nimage=false\nreason=y.md"}, all},
		{"a carriage return in a path", []string{"docs/a\rb.md"}, all},
		{"a tab in a web path", []string{"web/src/app/a\tb.tsx"}, all},
		{"a newline after a docs path", []string{"docs/ship.md", "web/src/app/x\ngo_test=false.tsx"}, all},
		{"no paths", nil, all},
		{"300 paths", many(300), "web_test e2e image"},
		{"301 paths", many(301), all},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := jobsOn(filter(t, tc.paths)); got != tc.want {
				t.Errorf("%v: got %s, want %s", tc.paths, got, tc.want)
			}
		})
	}
	t.Run("no path reaches the output", func(t *testing.T) {
		t.Parallel()
		for _, p := range []string{"notes.txt", "Makefile", "web/src/lib/api.ts"} {
			if got := filter(t, []string{p}); strings.Contains(got["reason"], p) {
				t.Errorf("reason carries the path %q: %s", p, got["reason"])
			}
		}
	})
	t.Run("not a pull request", func(t *testing.T) {
		t.Parallel()
		if got := jobsOn(filter(t, []string{"docs/ship.md"}, "--all", "push")); got != all {
			t.Errorf("--all: got %s, want %s", got, all)
		}
	})
	t.Run("the last path without a NUL", func(t *testing.T) {
		t.Parallel()
		cmd := exec.Command("bash", filepath.Join(repoRoot(t), ".github", "ci-changes.sh"))
		cmd.Stdin = strings.NewReader("docs/ship.md\x00Makefile")
		out, err := cmd.Output()
		if err != nil || !strings.Contains(string(out), "web_test=true") {
			t.Errorf("Makefile last without a NUL was dropped: %v\n%s", err, out)
		}
	})
}

// A path a test reads from outside its own side must turn that side's tests
// on, or the filter could skip the test that reads it. This finds every
// relative path written in a test (a string that starts with ..), resolves it
// and asks the filter. It sees only paths written as literals: a test that
// builds one from parts, from the repo root or from web/ is listed in
// rootReaders or webRootReaders with what it reads. internal/buildtest is
// left out because it runs in go-static on every pull request.
func TestCIChangesCoversWhatTestsRead(t *testing.T) {
	t.Parallel()
	root := repoRoot(t)

	// Tests that walk from the repo root, and what they read there.
	rootReaders := map[string][]string{
		// .go files outside web: all are under internal/ and cmd/, and a .go
		// file anywhere else is not on the filter's list.
		"internal/dates/american_test.go": nil,
		// Every .go file under internal/ and cmd/, for home.Refused literals.
		"internal/kit/fail_test.go": nil,
		// Every .go file under internal/ and cmd/, for calls of WithLogLines.
		"internal/kit/stamp_test.go": nil,
		// Every _test.go file under internal/ and cmd/, for sends on the
		// default transport.
		"internal/apitest/transport_test.go": nil,
		"internal/goals/names_test.go":       {"web/src/lib/x.ts", "web/src/test/x.ts", "api/openapi.json"},
		// Built with -tags composesmoke, run by the compose job.
		"internal/composesmoke/smoke_test.go": {"deploy/compose.yml", "deploy/compose.staging.yml"},
	}
	// Web tests that read from the working directory (web/) or through a bare
	// '..' part, and what they read.
	webRootReaders := map[string][]string{
		"web/src/shared/ds/theme/components/Paper.test.ts": {"web/src/shared/ds/theme/components/Paper.module.css"},
		"web/src/shared/ds/layout/TileGrid.test.ts":        {"web/src/shared/ds/layout/TileGrid.module.css"},
		"web/src/shared/ds/layout/boardFit.test.ts":        {"web/src/shared/ds/layout/WallScreen.module.css", "web/src/shared/ds/layout/TileGrid.module.css"},
		"web/src/shared/ds/layout/WallScreen.test.tsx":     {"web/src/shared/ds/layout/WallScreen.module.css", "web/index.html"},
		"web/src/shared/ds/touchSize.test.tsx": {
			"web/src/shared/ds/internal/press.module.css",
			"web/src/shared/ds/meals/AheadPill.module.css",
			"web/src/shared/ds/meals/DinnerMarks.module.css",
		},
		// Every source file under web/src.
		"web/src/lib/activity.test.ts": {"web/src/app/x.ts", "web/src/modules/x/x.tsx", "web/src/shared/x.ts"},
		// Every source file under web/src, to find who names willAsk.
		"web/src/lib/willAsk.test.ts": {"web/src/app/x.ts", "web/src/modules/x/x.tsx", "web/src/shared/x.ts"},
		// Every store file under web/src/shared, and the setup file.
		"web/src/test/setupResets.test.ts": {"web/src/shared/x.ts", "web/src/test/setup.ts"},
		// Every source file under web/src, for parts imported from
		// @mantine/core, and Mantine's style files, which come with yarn.lock.
		"web/src/app/mantineStyles.test.ts": {"web/src/app/x.ts", "web/src/modules/x/x.tsx", "web/src/shared/x.ts", "web/yarn.lock"},
		// Every source file under web/src, for parts imported from
		// @mantine/schedule, the list in vite.config.ts, and Mantine's files,
		// which come with yarn.lock.
		"web/src/app/scheduleStyles.test.ts": {"web/src/app/x.ts", "web/src/modules/x/x.tsx", "web/src/shared/x.ts", "web/vite.config.ts", "web/yarn.lock"},
		// Files under web/src, by path from it.
		"web/src/app/tileChecklist.test.tsx": {"web/src/app/x.tsx", "web/src/modules/x/x.tsx"},
	}
	for test, paths := range webRootReaders {
		rootReaders[test] = paths
	}
	fromRoot := map[string]*regexp.Regexp{
		"go":  regexp.MustCompile(`filepath\.Join\("\.\.", "\.\."|filepath\.Abs\("\.\./\.\."\)|repoRoot\(`),
		"web": regexp.MustCompile("process\\.cwd\\(\\)|['\"`]\\.\\.['\"`]"),
	}
	goLit := regexp.MustCompile("\"(\\.\\.(?:/[^\"\\s]*)?)\"|`(\\.\\.(?:/[^`\\s]*)?)`")
	webLit := regexp.MustCompile("['\"`](\\.\\.(?:/[^'\"`\\s]*)?)['\"`]")

	type read struct{ test, path, side string }
	var reads []read
	seenRoot := map[string]bool{}

	walk := func(dir string, isTest func(string) bool, lit *regexp.Regexp, side string, inside func(string) bool) {
		err := filepath.WalkDir(filepath.Join(root, dir), func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if d.Name() == "node_modules" || d.Name() == "buildtest" {
					return filepath.SkipDir
				}
				return nil
			}
			if !isTest(d.Name()) {
				return nil
			}
			src, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(root, p)
			rel = filepath.ToSlash(rel)
			if fromRoot[side].Match(src) {
				if _, ok := rootReaders[rel]; !ok {
					t.Errorf("%s reads from the repo root or web/: list what it reads in rootReaders or webRootReaders", rel)
				}
				seenRoot[rel] = true
			}
			for _, m := range lit.FindAllSubmatch(src, -1) {
				l := string(m[1])
				if l == "" && len(m) > 2 {
					l = string(m[2])
				}
				target := path.Join(path.Dir(rel), l)
				if target == ".." || strings.HasPrefix(target, "../") || inside(target) {
					continue
				}
				if target == "." {
					if _, ok := rootReaders[rel]; !ok {
						t.Errorf("%s reads from the repo root or web/: list what it reads in rootReaders or webRootReaders", rel)
					}
					seenRoot[rel] = true
					continue
				}
				matches, _ := filepath.Glob(filepath.Join(root, target))
				for _, m := range matches {
					r, _ := filepath.Rel(root, m)
					reads = append(reads, read{rel, filepath.ToSlash(r), side})
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	goSide := func(p string) bool { return strings.HasPrefix(p, "internal/") || strings.HasPrefix(p, "cmd/") }
	walk("internal", func(n string) bool { return strings.HasSuffix(n, "_test.go") }, goLit, "go", goSide)
	walk("cmd", func(n string) bool { return strings.HasSuffix(n, "_test.go") }, goLit, "go", goSide)
	walk(filepath.Join("web", "src"), func(n string) bool {
		return strings.HasSuffix(n, ".test.ts") || strings.HasSuffix(n, ".test.tsx")
	}, webLit, "web", func(p string) bool { return strings.HasPrefix(p, "web/") })

	for test, paths := range rootReaders {
		if !seenRoot[test] {
			t.Errorf("rootReaders lists %s, which no longer reads from the root: take it out", test)
		}
		side := "go"
		if strings.HasPrefix(test, "web/") {
			side = "web"
		}
		for _, p := range paths {
			reads = append(reads, read{test, p, side})
		}
	}
	if len(reads) == 0 {
		t.Fatal("found no test reading across the line; the search is broken")
	}
	for _, r := range reads {
		got := filter(t, []string{r.path})
		key := r.side + "_test"
		if r.test == "internal/composesmoke/smoke_test.go" {
			key = "image"
		}
		if got[key] != "true" {
			t.Errorf("%s reads %s, but a change to it alone leaves %s off (%s)", r.test, r.path, key, got["reason"])
		}
	}
}

// gitIn runs git in dir as a made-up author and returns its trimmed output.
func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "commit.gpgsign=false", "-c", "init.defaultBranch=main"}, args...)...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=Alex", "GIT_AUTHOR_EMAIL=alex@example.com",
		"GIT_COMMITTER_NAME=Alex", "GIT_COMMITTER_EMAIL=alex@example.com", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// commitFiles writes (or, for an empty body, deletes) files in dir and commits.
func commitFiles(t *testing.T, dir string, files map[string]string) string {
	t.Helper()
	for name, body := range files {
		p := filepath.Join(dir, name)
		if body == "" {
			if err := os.Remove(p); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gitIn(t, dir, "add", "-A")
	gitIn(t, dir, "commit", "-q", "--allow-empty", "-m", "change")
	return gitIn(t, dir, "rev-parse", "HEAD")
}

// make ci-changes in a scratch repository: the pull request's own files
// decide, read by the base's copy of the script, however stale the head.
func TestCIChangesReadsThePullRequestsOwnFiles(t *testing.T) {
	t.Parallel()
	script, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "ci-changes.sh"))
	if err != nil {
		t.Fatal(err)
	}
	const all = "go_test web_test e2e image"
	lies := "#!/usr/bin/env bash\nprintf 'go_test=false\\nweb_test=false\\ne2e=false\\nimage=false\\nreason=lie\\n'\n"
	start := map[string]string{
		".github/ci-changes.sh": string(script),
		"web/src/app/A.tsx":     "a\n",
		"internal/a/a.go":       "package a\n",
		"docs/x.md":             "x\n",
	}
	tests := []struct {
		name string
		root map[string]string // the first commit, which both sides share
		head []map[string]string
		main []map[string]string // commits on main after the head branched
		bad  bool                // no merge base: the head is a root of its own
		want string              // "" means make must fail
	}{
		{
			"a stale head is judged on its own files", start,
			[]map[string]string{{"web/src/app/A.tsx": "b\n"}},
			[]map[string]string{{"internal/a/a.go": "package a // newer\n"}, {"Makefile": "x:\n", "docs/y.md": "y\n"}},
			false, "web_test e2e image",
		},
		{
			"a head from before the script, judged by the base's",
			map[string]string{"web/src/app/A.tsx": "a\n"},
			[]map[string]string{{"docs/x.md": "x\n"}},
			[]map[string]string{{".github/ci-changes.sh": string(script)}},
			false, "none",
		},
		{
			"a head that deletes the script runs everything", start,
			[]map[string]string{{".github/ci-changes.sh": ""}},
			nil, false, all,
		},
		{
			"a head that makes the script lie runs everything", start,
			[]map[string]string{{".github/ci-changes.sh": lies, "docs/x.md": "y\n"}},
			nil, false, all,
		},
		{"a head with no changes runs everything", start, []map[string]string{{}}, nil, false, all},
		{
			"a base without the script fails",
			map[string]string{"web/src/app/A.tsx": "a\n"},
			[]map[string]string{{"web/src/app/A.tsx": "b\n"}},
			nil, false, "",
		},
		{"no merge base fails", start, []map[string]string{{"web/src/app/A.tsx": "b\n"}}, nil, true, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			gitIn(t, dir, "init", "-q")
			commitFiles(t, dir, tc.root)
			if tc.bad {
				gitIn(t, dir, "checkout", "-q", "--orphan", "head")
				gitIn(t, dir, "rm", "-rq", "--cached", ".")
			} else {
				gitIn(t, dir, "checkout", "-q", "-b", "head")
			}
			var head string
			for _, c := range tc.head {
				head = commitFiles(t, dir, c)
			}
			gitIn(t, dir, "checkout", "-q", "-f", "main")
			base := gitIn(t, dir, "rev-parse", "HEAD")
			for _, c := range tc.main {
				base = commitFiles(t, dir, c)
			}
			// CI's checkout is the merge commit: the pull request on top of main.
			if !tc.bad {
				gitIn(t, dir, "merge", "-q", "--no-edit", "head")
			}
			cmd := exec.Command("make", "-s", "--no-print-directory", "-f", filepath.Join(repoRoot(t), "Makefile"),
				"ci-changes", "CHANGES_BASE="+base, "CHANGES_HEAD="+head)
			cmd.Dir = dir
			var stderr strings.Builder
			cmd.Stderr = &stderr
			out, err := cmd.Output()
			if tc.want == "" {
				if err == nil {
					t.Errorf("want make to fail, got:\n%s", out)
				}
				return
			}
			if err != nil {
				t.Fatalf("make ci-changes: %v\n%s%s", err, out, stderr.String())
			}
			got := map[string]string{}
			for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
				k, v, _ := strings.Cut(line, "=")
				got[k] = v
			}
			if g := jobsOn(got); g != tc.want {
				t.Errorf("got %s, want %s (%s)", g, tc.want, got["reason"])
			}
		})
	}
	t.Run("not a pull request without the script fails", func(t *testing.T) {
		t.Parallel()
		cmd := exec.Command("make", "-s", "--no-print-directory", "-f", filepath.Join(repoRoot(t), "Makefile"), "ci-changes")
		cmd.Dir = t.TempDir()
		if out, err := cmd.CombinedOutput(); err == nil {
			t.Errorf("want make to fail with no script, got:\n%s", out)
		}
	})
}

// ci-changes takes only full shas, and a head whenever it has a base.
func TestCIChangesRefusesBadShas(t *testing.T) {
	t.Parallel()
	sha := strings.Repeat("a", 40)
	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{"a base without a head", []string{"CHANGES_BASE=" + sha}, "CHANGES_HEAD must be a full commit sha"},
		{"a short base", []string{"CHANGES_BASE=abc", "CHANGES_HEAD=" + sha}, "CHANGES_BASE must be a full commit sha"},
		{"a short head", []string{"CHANGES_BASE=" + sha, "CHANGES_HEAD=abc"}, "CHANGES_HEAD must be a full commit sha"},
		{"a head with a space", []string{"CHANGES_BASE=" + sha, "CHANGES_HEAD=" + sha + " x"}, "CHANGES_HEAD must be a full commit sha"},
		{"HEAD by name", []string{"CHANGES_BASE=" + sha, "CHANGES_HEAD=HEAD"}, "CHANGES_HEAD must be a full commit sha"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			out, err := runMake(t, nil, append([]string{"ci-changes"}, tc.args...)...)
			if err == nil || !strings.Contains(out, tc.want) {
				t.Errorf("want refused with %q, got %v:\n%s", tc.want, err, out)
			}
		})
	}
}

package buildtest

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// ciJobs reads .github/workflows/ci.yml and returns each top-level job's text
// by name. The file is read as text, not parsed: a job starts at a line of
// two spaces and a name, and runs to the next one.
func ciJobs(t *testing.T) (all string, jobs map[string]string) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	all = string(b)
	_, body, ok := strings.Cut(all, "\njobs:\n")
	if !ok {
		t.Fatal("ci.yml has no jobs:")
	}
	head := regexp.MustCompile(`(?m)^  ([a-z][a-z0-9-]*):\s*$`)
	idx := head.FindAllStringSubmatchIndex(body, -1)
	jobs = map[string]string{}
	for i, m := range idx {
		end := len(body)
		if i+1 < len(idx) {
			end = idx[i+1][0]
		}
		jobs[body[m[2]:m[3]]] = body[m[0]:end]
	}
	return all, jobs
}

func makeVar(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(repoRoot(t), "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?m)^` + name + ` := (.+)$`).FindSubmatch(b)
	if m == nil {
		t.Fatalf("Makefile has no %s :=", name)
	}
	return strings.TrimSpace(string(m[1]))
}

// CI calls make targets and never restates a tool's command line, so the gate
// and `make check` cannot drift apart.
func TestCIRunsMakeTargetsNotToolCommands(t *testing.T) {
	t.Parallel()
	all, _ := ciJobs(t)
	for _, banned := range []string{"go test", "go vet", "golangci-lint", "vitest", "yarn test", "yarn lint", "tsc ", "govulncheck"} {
		for _, line := range strings.Split(all, "\n") {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "#") {
				continue
			}
			if strings.Contains(trimmed, banned) {
				t.Errorf("ci.yml restates %q: %s", banned, trimmed)
			}
		}
	}
}

// Branch protection requires go, web, image and e2e by name. All four are
// summaries: they depend on the change detection and every job under them,
// run even when one failed or was skipped, and check each result.
func TestCISummaryJobsGateEveryShard(t *testing.T) {
	t.Parallel()
	_, jobs := ciJobs(t)
	for _, name := range []string{"go", "web", "image", "e2e"} {
		if jobs[name] == "" {
			t.Errorf("ci.yml has no job %q, which branch protection requires", name)
		}
	}
	needed := map[string]bool{}
	for _, tc := range []struct {
		summary string
		shards  []string
	}{
		{"go", []string{"changes", "go-static", "go-test-a", "go-test-b"}},
		{"web", []string{"changes", "web-static", "web-test"}},
		{"e2e", []string{"changes", "e2e-test"}},
		{"image", []string{"changes", "image-build"}},
	} {
		body := jobs[tc.summary]
		needs := regexp.MustCompile(`needs: \[(.*)\]`).FindStringSubmatch(body)
		if needs == nil {
			t.Errorf("%s has no needs list", tc.summary)
			continue
		}
		got := strings.Split(strings.ReplaceAll(needs[1], " ", ""), ",")
		if strings.Join(got, ",") != strings.Join(tc.shards, ",") {
			t.Errorf("%s needs %v, want %v", tc.summary, got, tc.shards)
		}
		if !strings.Contains(body, "if: always()") {
			t.Errorf("%s must run if: always(), or a failed shard leaves it skipped, which counts as passing", tc.summary)
		}
		if !strings.Contains(body, "!= ") && !strings.Contains(body, `= success`) {
			t.Errorf("%s does not check results", tc.summary)
		}
		for _, n := range got {
			needed[n] = true
		}
		for _, shard := range tc.shards {
			if jobs[shard] == "" {
				t.Errorf("%s needs %s, which is not a job", tc.summary, shard)
			}
		}
	}
	// Nothing is left outside the summaries: every check job is needed by one.
	for name := range jobs {
		switch name {
		case "go", "web", "e2e", "image", "compose", "changes":
			continue
		}
		if !needed[name] {
			t.Errorf("job %s is in neither summary, so a failure in it would not fail the gate", name)
		}
	}
}

// Each sharded job's matrix and its count in the Makefile are one number, and
// the job runs its make target with that count.
func TestCIShardsMatchTheMakefile(t *testing.T) {
	t.Parallel()
	_, jobs := ciJobs(t)
	for _, tc := range []struct {
		job, count, run string
	}{
		{"web-test", "WEB_SHARDS", "make ui-test SHARD=${{ matrix.shard }}/%d"},
		{"e2e-test", "E2E_SHARDS", "make ui-e2e SHARD=${{ matrix.shard }}/%d"},
	} {
		t.Run(tc.job, func(t *testing.T) {
			t.Parallel()
			var n int
			if _, err := fmt.Sscan(makeVar(t, tc.count), &n); err != nil || n < 1 {
				t.Fatalf("%s is not a number: %v", tc.count, err)
			}
			var want []string
			for i := 1; i <= n; i++ {
				want = append(want, fmt.Sprint(i))
			}
			body := jobs[tc.job]
			m := regexp.MustCompile(`shard: \[(.*)\]`).FindStringSubmatch(body)
			if m == nil {
				t.Fatalf("%s has no shard matrix", tc.job)
			}
			if got := strings.ReplaceAll(m[1], " ", ""); got != strings.Join(want, ",") {
				t.Errorf("%s matrix is [%s], want %s shards", tc.job, got, strings.Join(want, ", "))
			}
			if !strings.Contains(body, fmt.Sprintf(tc.run, n)) {
				t.Errorf("%s must run %s", tc.job, fmt.Sprintf(tc.run, n))
			}
			if !strings.Contains(body, "fail-fast: false") {
				t.Errorf("%s must not cancel the other shards when one fails", tc.job)
			}
		})
	}
}

// SHARD is taken only as i/N, a job of E2E_SHARDS, and runs that job's files.
func TestE2EShardIsChecked(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		shard string
		files string // what playwright is given; empty when SHARD is refused
	}{
		{"1/3", "e2e/layoutDays.spec.ts"},
		{"2/3", "e2e/layout.spec.ts "},
		{"3/3", "e2e/loadAgain.spec.ts "},
		{shard: "4/3"},
		{shard: "1/4"},
		{shard: "12/40"},
		{shard: "2"},
		{shard: "1//3"},
		{shard: "01/3"},
		{shard: "0/3"},
		{shard: "1/0"},
		{shard: "1/3 x"},
		{shard: "1/3;true"},
		{shard: "a/3"},
		{shard: "/3"},
	} {
		t.Run(tc.shard, func(t *testing.T) {
			t.Parallel()
			out, err := runMake(t, nil, "ui-e2e", "SHARD="+tc.shard)
			if tc.files != "" {
				if err != nil || !strings.Contains(out, "test:e2e "+tc.files) {
					t.Errorf("want playwright run on %s: %v\n%s", tc.files, err, out)
				}
				return
			}
			if err == nil || !strings.Contains(out, "SHARD must be i/N") {
				t.Errorf("SHARD=%q must be refused:\n%s", tc.shard, out)
			}
		})
	}
}

// Each CI job runs these targets; the gate, locally and in release.yml, runs
// all of them. A dry run shows what each one is made of.
func TestCITargetsAreInTheLocalGate(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		args   []string
		want   []string
		reject []string
	}{
		{"check runs the group guard", []string{"check"}, []string{"go list ", "uniq -d", "vitest list --filesOnly --shard="}, nil},
		{"check runs every package once", []string{"ci-go"}, []string{"-race -cover -count=1 ./cmd/... ./internal/...", "go vet"}, nil},
		{"go-static needs no database", []string{"ci-go-static"}, []string{"go vet", "uniq -d"}, []string{"test-db", "gotestsum", "docker compose"}},
		{"test-a is group A", []string{"test-a"}, []string{"PKGS='./internal/httpapi ./internal/idle", "./internal/money/..."}, nil},
		{"test-b is everything minus group A", []string{"test-b"}, []string{"comm -23 <(go list ./cmd/... ./internal/... | sort) <(go list ./internal/httpapi "}, nil},
		{"the static group needs no database", []string{"test-static"}, []string{"-race -cover -count=1 ./internal/buildtest"}, []string{"test-db", "docker compose"}},
		{"test-b leaves the static group out", []string{"test-b"}, []string{"<(go list ./internal/httpapi ", " ./internal/buildtest | sort)"}, nil},
		{"web-static has no unit tests", []string{"ci-web-static"}, []string{"vitest list --filesOnly", "vite build", "yarn deadcode"}, []string{"yarn test", "yarn vitest run"}},
		{"web-static checks the browser test jobs", []string{"ci-web-static"}, []string{"playwright test --list e2e/"}, nil},
		{"check checks the browser test jobs", []string{"check"}, []string{"playwright test --list e2e/"}, nil},
		{"no browser test shard runs every file", []string{"ui-e2e"}, []string{"test:e2e ;"}, []string{"--shard", ".spec.ts"}},
		{"the browser test builds without the type check", []string{"ui-e2e"}, []string{"vite build", "go build -trimpath"}, []string{"yarn build", "typecheck", "tsc"}},
		{"build keeps the type check", []string{"build"}, []string{"yarn build", "go build -trimpath"}, nil},
		{"a shard", []string{"ui-test", "SHARD=2/4"}, []string{"yarn test --shard=2/4"}, nil},
		{"no shard", []string{"ui-test"}, []string{"yarn test"}, []string{"--shard"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			out, err := runMake(t, nil, tc.args...)
			if err != nil {
				t.Fatalf("make failed: %v\n%s", err, out)
			}
			for _, w := range tc.want {
				if !strings.Contains(out, w) {
					t.Errorf("output lacks %q:\n%s", w, out)
				}
			}
			for _, r := range tc.reject {
				if strings.Contains(out, r) {
					t.Errorf("output has %q:\n%s", r, out)
				}
			}
		})
	}
}

// The two Go test halves start the same test Postgres as make test, so they
// keep its guards: the worker's own, and never one named from outside.
func TestCIGoTestHalvesKeepTheDatabaseGuards(t *testing.T) {
	t.Parallel()
	for _, target := range []string{"test-a", "test-b"} {
		t.Run(target, func(t *testing.T) {
			t.Parallel()
			out, err := runMake(t, nil, target, "WORKER=3")
			if err != nil {
				t.Fatalf("make failed: %v\n%s", err, out)
			}
			if !strings.Contains(out, "-p homedashboard-test-w3 ") {
				t.Errorf("want the worker's test database:\n%s", out)
			}
			if out, err := runMake(t, nil, target, "WORKER=3", "TEST_DB_PROJECT=homedashboard"); err == nil {
				t.Errorf("TEST_DB_PROJECT from outside must be refused:\n%s", out)
			}
			out, err = runMake(t, nil, target)
			if err != nil {
				t.Fatalf("make failed: %v\n%s", err, out)
			}
			if !strings.Contains(out, "-p homedashboard-test ") {
				t.Errorf("without WORKER want the shared test database:\n%s", out)
			}
		})
	}
}

// runMakeReal runs make for real (no -n) in the repository root. Only for
// targets that touch no database and no port.
func runMakeReal(t *testing.T, args ...string) (string, error) {
	t.Helper()
	// PKGS is named on the command line: a quick check's slot puts a narrower
	// one in the environment, and the groups are measured against all packages.
	cmd := exec.Command("make", append([]string{"--no-print-directory", "PKGS=./cmd/... ./internal/..."}, args...)...)
	cmd.Dir = repoRoot(t)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// go-groups-check is what keeps the two Go test halves exactly every package.
// It runs for real here: a group A naming a package that does not exist, or
// naming one twice, must fail the gate, and the real group A must pass.
func TestGoGroupsCheckFailsOnABadGroupA(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		groupA  string
		wantErr bool
		want    string
	}{
		{"the real group", "", false, "==> go test groups:"},
		{"a package that does not exist", "./internal/httpapi ./internal/nosuchpackage", true, "matches no package"},
		// go list names a package once however often it is listed, so a doubled
		// entry cannot put a package in both halves: B still leaves it out.
		{"a package twice", "./internal/httpapi ./internal/httpapi", false, "1 in A"},
		{"a pattern over a package already listed", "./internal/money/... ./internal/money", false, "==> go test groups:"},
		{"no group A at all", " ", true, "matches no package"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			args := []string{"go-groups-check"}
			if tc.groupA != "" {
				args = append(args, "GO_TEST_A="+tc.groupA)
			}
			out, err := runMakeReal(t, args...)
			if (err != nil) != tc.wantErr {
				t.Fatalf("error = %v, want error %v:\n%s", err, tc.wantErr, out)
			}
			if !strings.Contains(out, tc.want) {
				t.Errorf("output lacks %q:\n%s", tc.want, out)
			}
		})
	}
}

// ui-e2e-shards-check runs for real over two made-up spec files and a stand-in
// for yarn: a file in no job, in two or gone, and a job that lists no tests,
// each fail it.
func TestE2EShardsCheckHoldsEveryFileInOneJob(t *testing.T) {
	t.Parallel()
	web := t.TempDir()
	if err := os.Mkdir(filepath.Join(web, "e2e"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"e2e/a.spec.ts", "e2e/b.spec.ts"} {
		if err := os.WriteFile(filepath.Join(web, f), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	// "playwright test --list [files]": one test a file, none for FAKE_EMPTY.
	fake := filepath.Join(web, "yarn")
	script := "#!/usr/bin/env bash\nshift 3\ntest $# -gt 0 || set -- e2e/a.spec.ts e2e/b.spec.ts\n" +
		"for f; do test \"$f\" = \"$FAKE_EMPTY\" || echo \"  [wall] › $f:1:1 › one\"; done\n"
	if err := os.WriteFile(fake, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name            string
		one, two, empty string
		fails           bool
		want            string
	}{
		{name: "each in one job", one: "e2e/a.spec.ts", two: "e2e/b.spec.ts", want: "2 browser test jobs cover 2 tests"},
		{name: "a file in no job", one: "e2e/a.spec.ts", two: "e2e/a.spec.ts", fails: true, want: "in no browser test job (add to an E2E_FILES list in the Makefile): e2e/b.spec.ts"},
		{name: "a file in two jobs", one: "e2e/a.spec.ts e2e/b.spec.ts", two: "e2e/b.spec.ts", fails: true, want: "in two browser test jobs: e2e/b.spec.ts"},
		{name: "a file that is gone", one: "e2e/a.spec.ts e2e/b.spec.ts", two: "e2e/c.spec.ts", fails: true, want: "no such file: e2e/c.spec.ts"},
		{name: "a job with no files", one: "e2e/a.spec.ts e2e/b.spec.ts", fails: true, want: "job 2/2 lists no tests"},
		{name: "a job that lists no tests", one: "e2e/a.spec.ts", two: "e2e/b.spec.ts", empty: "e2e/b.spec.ts", fails: true, want: "job 2/2 lists no tests"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			out, err := runMakeReal(t, "ui-e2e-shards-check", "E2E_SHARDS=2", "WEB_DIR="+web, "YARN="+fake,
				"E2E_FILES_1="+tc.one, "E2E_FILES_2="+tc.two, "FAKE_EMPTY="+tc.empty)
			if (err != nil) != tc.fails {
				t.Fatalf("error = %v, want error %v:\n%s", err, tc.fails, out)
			}
			if !strings.Contains(out, tc.want) {
				t.Errorf("output lacks %q:\n%s", tc.want, out)
			}
		})
	}
}

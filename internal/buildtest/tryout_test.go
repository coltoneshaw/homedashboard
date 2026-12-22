package buildtest

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// tryout runs deploy/tryout.sh with a docker that only writes down what it
// was asked, in a repository made for the test.
func tryout(t *testing.T, args []string, env []string) (out, dir string, err error) {
	t.Helper()
	dir = t.TempDir()
	repo := filepath.Join(dir, "repo")
	bin := filepath.Join(dir, "bin")
	for _, d := range []string{repo, bin, filepath.Join(repo, "deploy")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	script, err := os.ReadFile(filepath.Join(repoRoot(t), "deploy/tryout.sh"))
	if err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{
		filepath.Join(repo, "deploy/tryout.sh"):   string(script),
		filepath.Join(repo, "deploy/compose.yml"): "name: x\n",
		filepath.Join(repo, "marker"):             "from the commit\n",
		filepath.Join(bin, "docker"):              "#!/bin/sh\necho \"docker $*\" >> \"$DOCKER_LOG\"\necho \"version=$VERSION env=$APP_ENV_FILE image=$IMAGE mock=$MOCK_IMAGE\" >> \"$DOCKER_LOG\"\n",
		filepath.Join(dir, "app.env"):             "POSTGRES_PASSWORD=x\n",
	} {
		mode := os.FileMode(0o644)
		if strings.HasSuffix(name, ".sh") || strings.HasSuffix(name, "/docker") {
			mode = 0o755
		}
		if err := os.WriteFile(name, []byte(body), mode); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range [][]string{
		{"init", "-q", "-b", "main"},
		{"add", "."},
		{"-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q", "-m", "first"},
	} {
		cmd := exec.Command("git", c...)
		cmd.Dir = repo
		if b, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", c, err, b)
		}
	}
	cmd := exec.Command("sh", append([]string{filepath.Join(repo, "deploy/tryout.sh")}, args...)...)
	cmd.Dir = dir
	cmd.Env = append([]string{"PATH=" + bin + ":" + os.Getenv("PATH"), "HOME=" + dir, "DOCKER_LOG=" + filepath.Join(dir, "docker.log")}, env...)
	b, err := cmd.CombinedOutput()
	return string(b), dir, err
}

func TestTryoutRefusals(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{"no arguments", nil, "usage:"},
		{"a name with a capital", []string{"Try", "app.env", "src"}, "lower-case"},
		{"a name with a space or shell word", []string{"a;b", "app.env", "src"}, "lower-case"},
		{"the deploy project", []string{"homedashboard-deploy", "app.env", "src"}, "dev, deploy or smoke"},
		{"the dev project", []string{"homedashboard", "app.env", "src"}, "dev, deploy or smoke"},
		{"a smoke project", []string{"homedashboard-smoke-ab12", "app.env", "src"}, "dev, deploy or smoke"},
		{"an empty project", []string{"", "app.env", "src"}, "usage:"},
		{"an empty env file name", []string{"try", "", "src"}, "usage:"},
		{"an empty source", []string{"try", "app.env", ""}, "usage:"},
		{"no env file", []string{"try", "missing.env", "src"}, "no env file"},
		{"the root as the source", []string{"try", "app.env", "/"}, "refusing SRC_DIR"},
		{"the root by slashes", []string{"try", "app.env", "//"}, "refusing SRC_DIR"},
		{"the current directory with a slash", []string{"try", "app.env", "./"}, "refusing SRC_DIR"},
		{"the parent directory", []string{"try", "app.env", "work/.."}, "refusing SRC_DIR"},
		{"a source holding the checkout", []string{"try", "app.env", "."}, "refusing SRC_DIR"},
		{"a ref that is no commit", []string{"try", "app.env", "src", "nope"}, "not a commit"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			out, dir, err := tryout(t, tc.args, nil)
			if err == nil || !strings.Contains(out, tc.want) {
				t.Fatalf("want a refusal with %q, got err=%v\n%s", tc.want, err, out)
			}
			if _, statErr := os.Stat(filepath.Join(dir, "docker.log")); statErr == nil {
				t.Fatal("docker ran after a refusal")
			}
		})
	}
}

func TestTryoutMovesTheOldSourceAsideAndBuilds(t *testing.T) {
	t.Parallel()
	out, dir, err := tryout(t, []string{"try-1", "app.env", "work/src"}, nil)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if b, err := os.ReadFile(filepath.Join(dir, "work/src/marker")); err != nil || string(b) != "from the commit\n" {
		t.Fatalf("the commit was not unpacked: %v %q", err, b)
	}
	for _, want := range []string{"commit:  ", "version: "} {
		if !strings.Contains(out, want) {
			t.Fatalf("output lacks %q:\n%s", want, out)
		}
	}
	log, _ := os.ReadFile(filepath.Join(dir, "docker.log"))
	for _, want := range []string{"compose -p try-1 --env-file " + dir + "/app.env -f " + dir + "/work/src/deploy/compose.yml up -d --build --wait", "env=" + dir + "/app.env", "image=homedashboard-tryout-try-1:", "mock=homedashboard-tryout-try-1-mock:"} {
		if !strings.Contains(string(log), want) {
			t.Fatalf("docker log lacks %q:\n%s", want, log)
		}
	}
	if strings.Contains(string(log), "compose.staging.yml") {
		t.Fatal("the staging overlay was added without TRYOUT_STAGING")
	}
}

func TestTryoutKeepsTheOldSource(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	src := filepath.Join(dir, "src")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "old"), []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	// The source named by absolute path, so the test can see beside it.
	out, logDir, err := tryout(t, []string{"try-2", "app.env", src}, []string{"TRYOUT_STAGING=yes"})
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	moved, _ := filepath.Glob(src + ".*")
	if len(moved) != 1 {
		t.Fatalf("want the old source moved aside once, got %v\n%s", moved, out)
	}
	if b, err := os.ReadFile(filepath.Join(moved[0], "old")); err != nil || string(b) != "old" {
		t.Fatalf("the old source was lost: %v", err)
	}
	if _, err := os.Stat(filepath.Join(src, "old")); err == nil {
		t.Fatal("the old file is still in the new source")
	}
	log, _ := os.ReadFile(filepath.Join(logDir, "docker.log"))
	if !strings.Contains(string(log), "-f "+src+"/deploy/compose.staging.yml") {
		t.Fatalf("TRYOUT_STAGING=yes did not put compose.staging.yml in the docker call:\n%s", log)
	}
}

//go:build composesmoke

// Package composesmoke runs the path a stranger follows on the deploy stack:
// the compose file and its staging overlay, built from this checkout, started
// under a project of its own on free ports, then driven over HTTP the way
// the first screen and a second one would be. It needs Docker and is not part
// of `go test ./...`: `make compose-smoke` runs it, and so does CI.
//
// Nothing here reaches another stack. The project name must start with
// "homedashboard-smoke-", the ports are taken from the kernel, the images
// carry the project's name, and teardown is `down -v` of that project only.
package composesmoke

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

const (
	projectPrefix = "homedashboard-smoke-"
	parentPIN     = "4821"
)

// stack is one running compose project.
type stack struct {
	t        *testing.T
	project  string
	app      string // http://127.0.0.1:<port>
	mock     string
	env      []string
	secrets  []string // never printed
	setupRe  *regexp.Regexp
	rootDir  string
	composes []string
	// picked says the ports were taken from the kernel, not given, so a
	// bind error on up may be answered by taking others once.
	picked bool
}

func randHex(t *testing.T, n int) string {
	t.Helper()
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(b)
}

func newStack(t *testing.T) *stack {
	t.Helper()
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	project := os.Getenv("COMPOSE_SMOKE_PROJECT")
	if project == "" {
		project = projectPrefix + randHex(t, 4)
	}
	if !strings.HasPrefix(project, projectPrefix) {
		t.Fatalf("project %q does not start with %q: this test never runs in another stack's name", project, projectPrefix)
	}
	appPort, mockPort := os.Getenv("COMPOSE_SMOKE_PORT"), os.Getenv("COMPOSE_SMOKE_MOCK_PORT")
	picked := appPort == "" && mockPort == ""
	if appPort == "" || mockPort == "" {
		picked := freePorts(t, 2)
		if appPort == "" {
			appPort = picked[0]
		}
		if mockPort == "" {
			mockPort = picked[1]
		}
	}
	if appPort == "8080" || mockPort == "8501" || appPort == mockPort {
		t.Fatalf("ports %s and %s include a default of the deploy stack or clash", appPort, mockPort)
	}
	password := randHex(t, 16)
	seal := make([]byte, 32)
	if _, err := rand.Read(seal); err != nil {
		t.Fatal(err)
	}
	sealKey := base64.StdEncoding.EncodeToString(seal)
	envFile := filepath.Join(t.TempDir(), "app.env")
	if err := os.WriteFile(envFile, []byte("INTEGRATIONS_SEAL_KEY="+sealKey+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	s := &stack{
		t: t, project: project, rootDir: root, picked: picked,
		app:     "http://127.0.0.1:" + appPort,
		mock:    "http://127.0.0.1:" + mockPort,
		secrets: []string{password, sealKey},
		setupRe: regexp.MustCompile(`Setup code: [A-Z0-9-]+`),
		composes: []string{
			"-p", project,
			// Not deploy/.env: nothing of the host's reaches the stack.
			"--env-file", os.DevNull,
			"-f", filepath.Join(root, "deploy/compose.yml"),
			"-f", filepath.Join(root, "deploy/compose.staging.yml"),
		},
	}
	s.env = append(hostEnv(),
		"POSTGRES_PASSWORD="+password,
		"APP_ENV_FILE="+envFile,
		"IMAGE="+project+":smoke", "MOCK_IMAGE="+project+"-mock:smoke",
		"VERSION=smoke",
	)
	s.setPorts(appPort, mockPort)
	t.Cleanup(s.teardown)
	// A run killed by `go test -timeout` skips Cleanup: say how to remove it.
	t.Logf("if this run is killed, remove it with: docker compose -p %s down -v --remove-orphans && docker image rm %s:smoke %s-mock:smoke", project, project, project)
	return s
}

// setPorts points the stack, and the environment compose reads, at these
// ports.
func (s *stack) setPorts(appPort, mockPort string) {
	s.app, s.mock = "http://127.0.0.1:"+appPort, "http://127.0.0.1:"+mockPort
	s.env = append(slices.DeleteFunc(s.env, func(kv string) bool {
		return strings.HasPrefix(kv, "APP_PORT=") || strings.HasPrefix(kv, "MOCK_PORT=") ||
			strings.HasPrefix(kv, "PUBLIC_URL=") || strings.HasPrefix(kv, "MOCK_PUBLIC_URL=")
	}), "APP_PORT="+appPort, "MOCK_PORT="+mockPort, "PUBLIC_URL="+s.app, "MOCK_PUBLIC_URL="+s.mock)
}

// up starts the stack. freePorts closes its listeners before Docker binds,
// so another process on a shared box can take a port in between: when the
// ports were picked here and up fails on a bind error, the half-started
// project is removed and others are picked, once.
func (s *stack) up(ctx context.Context) {
	s.t.Helper()
	args := []string{"up", "-d", "--build", "--wait", "--wait-timeout", "300"}
	out, err := s.compose(ctx, args...)
	if err != nil && s.picked && isBindError(out) {
		s.t.Logf("a picked port was taken before docker bound it; picking again once")
		_, _ = s.compose(ctx, "down", "-v", "--remove-orphans")
		again := freePorts(s.t, 2)
		s.setPorts(again[0], again[1])
		out, err = s.compose(ctx, args...)
	}
	if err != nil {
		s.t.Fatalf("docker compose up: %v\n%s", err, s.redact(out))
	}
}

// hostEnv is what docker needs from the host to find its daemon and nothing
// else, so AUTH_SSO_*, COOKIE_SECURE and the like never reach the stack.
func hostEnv() []string {
	var env []string
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		switch {
		case name == "PATH", name == "HOME", name == "USER", name == "TMPDIR", name == "XDG_RUNTIME_DIR", name == "XDG_CONFIG_HOME", name == "SSL_CERT_FILE",
			strings.HasPrefix(name, "DOCKER_"), strings.HasPrefix(name, "BUILDKIT_"), strings.HasPrefix(name, "BUILDX_"):
			env = append(env, kv)
		}
	}
	return env
}

// redact removes what must never be printed from compose output: the
// database password, the seal key and any setup code.
func (s *stack) redact(text string) string {
	for _, secret := range s.secrets {
		text = strings.ReplaceAll(text, secret, "[redacted]")
	}
	return s.setupRe.ReplaceAllString(text, "Setup code: [redacted]")
}

func (s *stack) compose(ctx context.Context, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "docker", append(append([]string{"compose"}, s.composes...), args...)...)
	cmd.Dir = s.rootDir
	cmd.Env = s.env
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	err := cmd.Run()
	return out.String(), err
}

func (s *stack) mustCompose(ctx context.Context, args ...string) string {
	s.t.Helper()
	out, err := s.compose(ctx, args...)
	if err != nil {
		s.t.Fatalf("docker compose %s: %v\n%s", args[0], err, s.redact(out))
	}
	return out
}

// teardown prints the logs when the run failed, then removes this project's
// containers, network and volume, and the images it built.
func (s *stack) teardown() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if s.t.Failed() {
		logs, _ := s.compose(ctx, "logs", "--no-color", "--timestamps")
		fmt.Fprintf(os.Stderr, "---- container logs of %s ----\n%s\n----\n", s.project, s.redact(logs))
	}
	_, _ = s.compose(ctx, "down", "-v", "--remove-orphans")
	for _, image := range []string{s.project + ":smoke", s.project + "-mock:smoke"} {
		_ = exec.CommandContext(ctx, "docker", "image", "rm", image).Run()
	}
}

// setupCodes are the codes the app has printed so far.
func (s *stack) setupCodes(ctx context.Context) []string {
	s.t.Helper()
	logs := s.mustCompose(ctx, "logs", "--no-color", "--no-log-prefix", "app")
	re := regexp.MustCompile(`Setup code: ([A-Z0-9]{4}-[A-Z0-9]{4}-[A-Z0-9]{4})\.`)
	found := re.FindAllStringSubmatch(logs, -1)
	codes := make([]string, 0, len(found))
	for _, m := range found {
		codes = append(codes, m[1])
	}
	return codes
}

// client is one browser: its own cookie jar.
type client struct {
	t            *testing.T
	base         string
	http         *http.Client
	lastLocation string
}

func (s *stack) browser() *client {
	jar, err := cookiejar.New(nil)
	if err != nil {
		s.t.Fatal(err)
	}
	return &client{t: s.t, base: s.app, http: &http.Client{
		Jar:     jar,
		Timeout: 30 * time.Second,
		// Redirects are followed by hand where a step needs them.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

// do sends a request and returns the status and body. A JSON body is
// encoded from in; the answer is decoded into out when it is not nil.
func (c *client) do(ctx context.Context, method, target string, in, out any) int {
	c.t.Helper()
	var body io.Reader
	if in != nil {
		raw, err := json.Marshal(in)
		if err != nil {
			c.t.Fatal(err)
		}
		body = bytes.NewReader(raw)
	}
	if !strings.HasPrefix(target, "http") {
		target = c.base + "/api/v1" + target
	}
	req, err := http.NewRequestWithContext(ctx, method, target, body)
	if err != nil {
		c.t.Fatal(err)
	}
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) Chrome/140.0 Safari/537.36")
	resp, err := c.http.Do(req)
	if err != nil {
		c.t.Fatalf("%s %s: %v", method, target, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if out != nil && len(raw) > 0 && resp.StatusCode < 300 {
		if err := json.Unmarshal(raw, out); err != nil {
			c.t.Fatalf("%s %s: bad JSON: %v", method, target, err)
		}
	}
	c.lastLocation = resp.Header.Get("Location")
	return resp.StatusCode
}

// page is the body of a GET that answers 200.
func (c *client) page(ctx context.Context, target string) string {
	c.t.Helper()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		c.t.Fatal(err)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		c.t.Fatalf("GET %s: %v", target, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		c.t.Fatalf("GET %s: status %d", target, resp.StatusCode)
	}
	return string(raw)
}

func (c *client) want(ctx context.Context, status int, method, target string, in, out any) {
	c.t.Helper()
	if got := c.do(ctx, method, target, in, out); got != status {
		c.t.Fatalf("%s %s: status %d, want %d", method, target, got, status)
	}
}

type session struct {
	Authenticated bool   `json:"authenticated"`
	DeviceID      int64  `json:"deviceId"`
	DeviceName    string `json:"deviceName"`
	DeviceKind    string `json:"deviceKind"`
	Role          string `json:"role"`
	CanAdmin      bool   `json:"canAdmin"`
	PersonID      int64  `json:"personId"`
}

type device struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type integrationState struct {
	Key   string `json:"key"`
	State string `json:"state"`
}

func waitFor(t *testing.T, what string, within time.Duration, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(within)
	for time.Now().Before(deadline) {
		if ok() {
			return
		}
		time.Sleep(time.Second)
	}
	t.Fatalf("timed out after %s waiting for %s", within, what)
}

func (s *stack) waitHealthy(ctx context.Context) {
	s.t.Helper()
	waitFor(s.t, "the app to answer its health check", 2*time.Minute, func() bool {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, s.app+"/api/v1/health", nil)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return false
		}
		defer resp.Body.Close()
		return resp.StatusCode == http.StatusOK
	})
}

// TestComposePath is one test, in order: each step needs the one before.
func TestComposePath(t *testing.T) {
	ctx := context.Background()
	s := newStack(t)

	// 1. Up with the staging overlay, built from this checkout. --wait holds
	// until the services are healthy (the database and the app both declare
	// a health check).
	s.up(ctx)
	s.waitHealthy(ctx)
	ps := s.mustCompose(ctx, "ps", "--format", "{{.Service}} {{.State}} {{.Health}}")
	for _, want := range []string{"app running healthy", "db running healthy", "mock running"} {
		if !strings.Contains(ps, want) {
			t.Fatalf("compose ps lacks %q:\n%s", want, ps)
		}
	}

	// 2. The setup code is the plain line in the app's log.
	codes := s.setupCodes(ctx)
	if len(codes) != 1 {
		t.Fatalf("the boot log has %d setup codes, want 1", len(codes))
	}

	// 3. The first browser redeems it as the first parent.
	first := s.browser()
	var checked struct {
		FirstParent string `json:"firstParent"`
	}
	first.want(ctx, 200, "POST", "/session/setup/check", map[string]string{"setupCode": codes[0]}, &checked)
	if checked.FirstParent != "new" {
		t.Fatalf("firstParent = %q, want new", checked.FirstParent)
	}
	var got session
	first.want(ctx, 201, "POST", "/session/setup", map[string]string{
		"setupCode": codes[0], "name": "Smoke Parent", "pin": parentPIN,
		"deviceName": "Smoke wall", "kind": "wall",
	}, &got)
	if !got.Authenticated || got.Role != "parent" || !got.CanAdmin || got.DeviceID == 0 {
		t.Fatalf("the first session is not a parent's on a device: %+v", got)
	}
	// The code is spent.
	if status := s.browser().do(ctx, "POST", "/session/setup/check", map[string]string{"setupCode": codes[0]}, nil); status != 404 {
		t.Fatalf("a spent setup code answered %d, want 404", status)
	}
	var again session
	first.want(ctx, 200, "GET", "/session", nil, &again)
	if again.Role != "parent" || again.DeviceID != got.DeviceID {
		t.Fatalf("GET /session after setup: %+v", again)
	}

	// 4. A second, unenrolled browser asks for a claim code; the parent
	// claims it; the second finishes and is an enrolled device.
	second := s.browser()
	var asked struct {
		Code string `json:"code"`
	}
	second.want(ctx, 201, "POST", "/session/claim", nil, &asked)
	var waiting struct {
		State string `json:"state"`
	}
	second.want(ctx, 200, "GET", "/session/claim", nil, &waiting)
	if waiting.State != "waiting" {
		t.Fatalf("claim state = %q, want waiting", waiting.State)
	}
	first.want(ctx, 200, "POST", "/devices/claims/check", map[string]string{"code": asked.Code}, nil)
	var claimed device
	first.want(ctx, 201, "POST", "/devices/claims", map[string]string{"code": asked.Code, "name": "Smoke tablet", "kind": "browser"}, &claimed)
	second.want(ctx, 200, "GET", "/session/claim", nil, &waiting)
	if waiting.State != "claimed" {
		t.Fatalf("claim state after the parent's claim = %q, want claimed", waiting.State)
	}
	second.want(ctx, 204, "POST", "/session/claim/finish", nil, nil)
	var tablet session
	second.want(ctx, 200, "GET", "/session", nil, &tablet)
	if tablet.DeviceID != claimed.ID || tablet.DeviceName != "Smoke tablet" || tablet.DeviceKind != "browser" {
		t.Fatalf("the second client is not the claimed device: %+v (claimed %+v)", tablet, claimed)
	}

	// 5. Health, and the live stream says hello.
	var health struct{ Status, Database string }
	first.want(ctx, 200, "GET", "/health", nil, &health)
	if health.Status != "ok" || health.Database != "ok" {
		t.Fatalf("health: %+v", health)
	}
	streamCtx, stop := context.WithTimeout(ctx, 20*time.Second)
	defer stop()
	req, _ := http.NewRequestWithContext(streamCtx, http.MethodGet, s.app+"/api/v1/events", nil)
	req.Header.Set("Accept", "text/event-stream")
	resp, err := first.http.Do(req)
	if err != nil {
		t.Fatalf("GET /events: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /events: status %d", resp.StatusCode)
	}
	hello := false
	for sc := bufio.NewScanner(resp.Body); sc.Scan(); {
		if strings.TrimSpace(sc.Text()) == "event: hello" {
			hello = true
			break
		}
	}
	resp.Body.Close()
	if !hello {
		t.Fatal("the live stream never sent hello")
	}

	// 6. Connect YNAB and Google through the stand-ins, sync each once.
	for _, key := range []string{"ynab", "google_calendar"} {
		var begun struct {
			URL string `json:"url"`
		}
		first.want(ctx, 200, "POST", "/integrations/"+key+"/authorize", nil, &begun)
		if !strings.HasPrefix(begun.URL, s.mock+"/") {
			t.Fatalf("%s: the sign-in address %q is not the stand-in's at %s", key, begun.URL, s.mock)
		}
		// YNAB's stand-in says yes at once and sends the browser back.
		// Google's asks which account first: take the first one, as a
		// parent would by tapping it.
		signIn := begun.URL
		if key == "google_calendar" {
			page := first.page(ctx, signIn)
			link := regexp.MustCompile(`href="([^"]+)"`).FindStringSubmatch(page)
			if link == nil {
				t.Fatalf("%s: the stand-in's account chooser has no account: %s", key, page)
			}
			base, err := url.Parse(signIn)
			if err != nil {
				t.Fatal(err)
			}
			next, err := base.Parse(html.UnescapeString(link[1]))
			if err != nil {
				t.Fatal(err)
			}
			signIn = next.String()
		}
		first.want(ctx, 302, "GET", signIn, nil, nil)
		back := first.lastLocation
		if !strings.HasPrefix(back, s.app+"/api/v1/integrations/"+key+"/authorize/callback") {
			t.Fatalf("%s: the stand-in sent the browser to %q", key, back)
		}
		first.want(ctx, 303, "GET", back, nil, nil)
		if want := s.app + "/admin/integrations?connect=done&integration=" + key; first.lastLocation != want {
			t.Fatalf("%s: the callback went to %q, want %q", key, first.lastLocation, want)
		}
		first.want(ctx, 200, "POST", "/integrations/"+key+"/sync", nil, nil)
	}
	assertConnected := func(who string) {
		t.Helper()
		var list struct {
			States []integrationState `json:"states"`
		}
		first.want(ctx, 200, "GET", "/integrations/states", nil, &list)
		for _, key := range []string{"ynab", "google_calendar"} {
			ok := false
			for _, st := range list.States {
				if st.Key == key {
					ok = st.State == "connected"
					if !ok {
						t.Fatalf("%s: %s is %q, want connected", who, key, st.State)
					}
				}
			}
			if !ok {
				t.Fatalf("%s: %s is not in the states: %+v", who, key, list.States)
			}
		}
	}
	assertConnected("after the sync")

	// 7. Restart the app container only: the data and both devices stay and
	// no second setup code is printed.
	s.mustCompose(ctx, "restart", "app")
	s.waitHealthy(ctx)
	var devices struct {
		Devices []device `json:"devices"`
	}
	waitFor(t, "the parent's PIN session to read after the restart", 30*time.Second, func() bool {
		return first.do(ctx, "GET", "/devices", nil, &devices) == 200
	})
	names := map[string]bool{}
	for _, d := range devices.Devices {
		names[d.Name] = true
	}
	if !names["Smoke wall"] || !names["Smoke tablet"] || len(devices.Devices) != 2 {
		t.Fatalf("devices after the restart: %+v", devices.Devices)
	}
	var wall, tab session
	first.want(ctx, 200, "GET", "/session", nil, &wall)
	second.want(ctx, 200, "GET", "/session", nil, &tab)
	if wall.DeviceID != got.DeviceID || tab.DeviceID != claimed.ID {
		t.Fatalf("after the restart the sessions are %+v and %+v", wall, tab)
	}
	if after := s.setupCodes(ctx); len(after) != 1 {
		t.Fatalf("the log holds %d setup codes after the restart, want still 1", len(after))
	}
	assertConnected("after the restart")

	// 8. Teardown is the cleanup: down -v of this project only.
}

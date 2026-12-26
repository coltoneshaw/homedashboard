package buildtest

import (
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// composeBody reads a file under the repository root with every comment
// removed, so a rule below judges what Compose reads, not what it explains.
func composeBody(t *testing.T, rel string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), rel))
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	for line := range strings.SplitSeq(string(raw), "\n") {
		if i := strings.Index(line, "#"); i >= 0 {
			line = line[:i]
		}
		b.WriteString(line)
		b.WriteString("\n")
	}
	return b.String()
}

// TestPlainComposePinsNoNetwork holds https off free of any pinned network:
// a plain start must never ask Docker for a fixed range (issue of release
// 0.13.0, where a pinned 172.31 range clashed with a second stack).
func TestPlainComposePinsNoNetwork(t *testing.T) {
	t.Parallel()
	body := composeBody(t, "deploy/compose.yml")
	for _, word := range []string{"ipam", "subnet", "ip_range", "ipv4_address", "gateway", "front", "HTTPS_", "caddy", "profiles: [https]"} {
		t.Run(word, func(t *testing.T) {
			t.Parallel()
			if strings.Contains(body, word) {
				t.Errorf("deploy/compose.yml holds %q: https and its pinned network live in deploy/compose.https.yml", word)
			}
		})
	}
}

// TestHTTPSRangeIsOutsideDockersPools holds the https overlay's defaults out
// of Docker's default address pools (172.17.0.0/16 to 172.31.0.0/16 and
// 192.168.0.0/16) and consistent with each other.
func TestHTTPSRangeIsOutsideDockersPools(t *testing.T) {
	t.Parallel()
	body := composeBody(t, "deploy/compose.https.yml")
	if strings.Contains(body, "profiles") {
		t.Error("deploy/compose.https.yml names a profile: including the file is the switch")
	}
	if strings.Contains(body, "HTTPS_GATEWAY") {
		t.Error("deploy/compose.https.yml names HTTPS_GATEWAY: the three settings are HTTPS_SUBNET, HTTPS_IP_RANGE and HTTPS_PROXY_IP")
	}
	def := func(name string) string {
		m := regexp.MustCompile(`\$\{` + name + `:-([^}]+)\}`).FindStringSubmatch(body)
		if m == nil {
			t.Fatalf("deploy/compose.https.yml has no default for %s", name)
		}
		return m[1]
	}
	subnet := netip.MustParsePrefix(def("HTTPS_SUBNET"))
	ipRange := netip.MustParsePrefix(def("HTTPS_IP_RANGE"))
	proxy := netip.MustParseAddr(def("HTTPS_PROXY_IP"))
	pools := []netip.Prefix{netip.MustParsePrefix("172.16.0.0/12"), netip.MustParsePrefix("192.168.0.0/16")}
	rows := []struct {
		name string
		bad  bool
	}{
		{"the subnet is inside a default pool", pools[0].Overlaps(subnet) || pools[1].Overlaps(subnet)},
		{"the range is outside the subnet", !subnet.Contains(ipRange.Addr()) || ipRange.Bits() < subnet.Bits()},
		{"the proxy address is outside the subnet", !subnet.Contains(proxy)},
		{"the proxy address is inside the range Docker hands out", ipRange.Contains(proxy)},
	}
	for _, r := range rows {
		t.Run(r.name, func(t *testing.T) {
			t.Parallel()
			if r.bad {
				t.Errorf("%s: subnet %s, range %s, proxy %s", r.name, subnet, ipRange, proxy)
			}
		})
	}
	trust := proxy.String() + "/32"
	for _, rel := range []string{"README.md", "deploy/compose.yml"} {
		t.Run("trust in "+rel, func(t *testing.T) {
			t.Parallel()
			raw, err := os.ReadFile(filepath.Join(repoRoot(t), rel))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(raw), trust) {
				t.Errorf("%s does not give AUTH_TRUSTED_PROXIES as %s", rel, trust)
			}
		})
	}
}

// TestHTTPSIsTurnedOnByComposeFile holds the docs to the one switch: the
// COMPOSE_FILE line in deploy/.env, never a profile.
func TestHTTPSIsTurnedOnByComposeFile(t *testing.T) {
	t.Parallel()
	root := repoRoot(t)
	rows := []struct {
		file, want string
		banned     []string
	}{
		{"README.md", "COMPOSE_FILE=compose.yml:compose.https.yml", []string{"--profile https", "profile https"}},
		{"docs/ship.md", "", []string{"--profile https"}},
		{"docs/kiosk.md", "", []string{"--profile https"}},
	}
	for _, r := range rows {
		t.Run(r.file, func(t *testing.T) {
			t.Parallel()
			raw, err := os.ReadFile(filepath.Join(root, r.file))
			if err != nil {
				t.Fatal(err)
			}
			if r.want != "" && !strings.Contains(string(raw), r.want) {
				t.Errorf("%s does not say %q", r.file, r.want)
			}
			for _, b := range r.banned {
				if strings.Contains(string(raw), b) {
					t.Errorf("%s still says %q", r.file, b)
				}
			}
		})
	}
}

// TestHTTPSProofRunsOnlyItsScript checks make compose-https-proof by dry run:
// in CI it runs the proof script with the household's COMPOSE_FILE and project
// name taken away, so it never joins a stack it did not make; anywhere else it
// refuses, since it builds images and binds 80, 443 and 8080.
func TestHTTPSProofRunsOnlyItsScript(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		env     []string
		wantErr bool
		want    string
	}{
		{"in CI", []string{"CI=true"}, false, "env -u COMPOSE_PROJECT_NAME -u COMPOSE_FILE bash .github/compose-https-proof.sh"},
		{"outside CI", nil, true, "runs only in CI"},
		{"CI set to something else", []string{"CI=1"}, true, "runs only in CI"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			out, err := runMake(t, tc.env, "-n", "compose-https-proof")
			if tc.wantErr {
				if err == nil || !strings.Contains(out, tc.want) {
					t.Fatalf("make -n compose-https-proof: err %v, want a refusal naming %q\n%s", err, tc.want, out)
				}
				if strings.Contains(out, "bash .github") {
					t.Errorf("the refusal still printed the script:\n%s", out)
				}
				return
			}
			if err != nil {
				t.Fatalf("make -n compose-https-proof: %v\n%s", err, out)
			}
			if strings.TrimSpace(out) != tc.want {
				t.Errorf("make -n compose-https-proof printed\n%s\nwant\n%s", out, tc.want)
			}
		})
	}
}

// TestHTTPRedirectNamesThePublishedPort holds the port 80 redirect to the
// https port compose publishes: HTTPS_PORT is named after the host, unless it
// is 443. It runs the Caddyfile's map rows in order, as Caddy does (its
// patterns are Go regular expressions), over the values README offers.
func TestHTTPRedirectNamesThePublishedPort(t *testing.T) {
	t.Parallel()
	body := composeBody(t, "deploy/https/Caddyfile")
	if !strings.Contains(body, "map {$HTTPS_PORT:443} {https_port_suffix}") {
		t.Fatal("Caddyfile: no map from HTTPS_PORT to {https_port_suffix}")
	}
	if !strings.Contains(body, "redir https://{host}{https_port_suffix}{uri} permanent") {
		t.Fatal("Caddyfile: the redirect does not name {https_port_suffix}")
	}
	if !strings.Contains(composeBody(t, "deploy/compose.https.yml"), "HTTPS_PORT: ${HTTPS_PORT:-443}") {
		t.Fatal("compose.https.yml: HTTPS_PORT does not reach Caddy")
	}
	row := regexp.MustCompile(`(?m)^\s*~(\S+)\s+"([^"]*)"\s*$`)
	rows := row.FindAllStringSubmatch(body, -1)
	if len(rows) == 0 {
		t.Fatal("Caddyfile: no regular expression rows in the map")
	}
	suffix := func(port string) string {
		for _, r := range rows {
			re := regexp.MustCompile(r[1])
			if re.MatchString(port) {
				return re.ReplaceAllString(port, r[2])
			}
		}
		return ""
	}
	for _, c := range []struct{ port, want string }{
		{"443", ""},
		{"8443", ":8443"},
		{"192.168.1.20:443", ""},
		{"192.168.1.20:8443", ":8443"},
		{"4443", ":4443"},
		{"1443", ":1443"},
	} {
		t.Run(c.port, func(t *testing.T) {
			t.Parallel()
			if got := suffix(c.port); got != c.want {
				t.Fatalf("HTTPS_PORT=%s: redirect suffix %q, want %q", c.port, got, c.want)
			}
		})
	}
}

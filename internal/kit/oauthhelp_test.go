package kit_test

import (
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/outside"
)

func TestOAuthHelpNamesTheFirstThingInTheWay(t *testing.T) {
	t.Parallel()
	sealing, err := outside.NewRuntime("test", "dGVzdC1zZWFsLWtleS10ZXN0LXNlYWwta2V5LTEyMzQ=")
	if err != nil {
		t.Fatal(err)
	}
	without, err := outside.NewRuntime("test", "")
	if err != nil {
		t.Fatal(err)
	}
	client := outside.SecretsOf(map[string]map[string]string{"x": {"CLIENT_ID": "i", "CLIENT_SECRET": "s"}})
	idOnly := outside.SecretsOf(map[string]map[string]string{"x": {"CLIENT_ID": "i"}})
	plain, strict := &home.Integration{Key: "x", OAuth: &outside.OAuth{}}, &home.Integration{Key: "x", OAuth: &outside.OAuth{NeedsHTTPS: true}}
	cases := []struct {
		name     string
		i        *home.Integration
		public   string
		runtime  *outside.Runtime
		secrets  outside.Secrets
		redirect string
		can      bool
		because  string
	}{
		{"ready", plain, "http://wall.test", sealing, client, "http://wall.test/api/v1/integrations/x/authorize/callback", true, ""},
		{"no client secret", plain, "http://wall.test", sealing, idOnly, "http://wall.test/api/v1/integrations/x/authorize/callback", false, "missing_client"},
		{"no seal key", plain, "http://wall.test", without, client, "http://wall.test/api/v1/integrations/x/authorize/callback", false, "no_seal_key"},
		{"no public address", plain, "", sealing, client, "", false, "no_public_url"},
		{"http where https is needed", strict, "http://wall.test", sealing, client, "http://wall.test/api/v1/integrations/x/authorize/callback", false, "public_url_not_https"},
		{"https where https is needed", strict, "https://wall.test", sealing, client, "https://wall.test/api/v1/integrations/x/authorize/callback", true, ""},
		{"this machine where https is needed", strict, "http://localhost:8080", sealing, client, "http://localhost:8080/api/v1/integrations/x/authorize/callback", true, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			d := home.Deps{PublicURL: tc.public, Outside: tc.runtime}
			redirect, can, because := kit.OAuthHelp(d, tc.i, tc.secrets)
			if redirect != tc.redirect || can != tc.can || because != tc.because {
				t.Fatalf("got %q %v %q", redirect, can, because)
			}
		})
	}
}

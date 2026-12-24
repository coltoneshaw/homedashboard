package money_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// readerOf is one of the readers every who-sees-what table runs: a parent,
// each kid, the wall with nobody signed in, a wall a parent locked and left,
// and a token that reads or writes.
func readerOf(t *testing.T, env *apitest.Env, reader string) *apitest.Client {
	t.Helper()
	switch reader {
	case "a parent":
		return env.AsParent(t)
	case "Fi", "Wren":
		return env.AsPerson(t, env.Person(t, reader).ID)
	case "the wall":
		return env.AsDevice(t)
	case "a locked wall":
		return lockedWall(t, env)
	case "a reading token":
		return env.AsService(t, "read")
	case "a writing token":
		return env.AsService(t, "write")
	default:
		t.Fatalf("no reader %q", reader)
		return nil
	}
}

// lockedWall is a wall a parent has locked and left, with nobody on it.
func lockedWall(t *testing.T, env *apitest.Env) *apitest.Client {
	t.Helper()
	wall := env.AsDevice(t)
	pin, _, err := env.Auth.OpenPinSession(context.WithoutCancel(t.Context()), wall.DeviceID, env.Person(t, "Alex").ID)
	if err != nil {
		t.Fatal(err)
	}
	by := wall.With("X-Signed-In", "yes")
	by.SetCookie(auth.PinCookieName, pin)
	apitest.WantStatus(t, apitest.Do(t, by, http.MethodPut, "/api/v1/session/lock", wire.ScreenLock{IsLocked: true}), http.StatusOK)
	return wall
}

// decodeRaw reads a 200 answer, as it came and decoded.
func decodeRaw[T any](t *testing.T, resp *http.Response) (string, T) {
	t.Helper()
	apitest.WantStatus(t, resp, http.StatusOK)
	raw, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	var out T
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	return string(raw), out
}

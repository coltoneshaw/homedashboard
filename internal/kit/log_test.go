package kit_test

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

func TestAFailureIsLoggedWithWhoseRequestItWas(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	// The logger a module is given: it already says whose it is.
	log := home.Deps{Log: slog.New(slog.NewTextHandler(&out, nil))}.For("chores").Log

	ctx := kit.WithRequestID(t.Context(), "a1b2c3")
	ctx = auth.With(ctx, auth.Identity{Principal: auth.Principal{Kind: auth.KindPIN, PersonID: 4, DeviceID: 2}})
	_ = kit.Fail(ctx, log, errors.New("disk full"))

	line := out.String()
	for _, want := range []string{
		"level=ERROR", `msg="request failed"`, `error="disk full"`, "module=chores",
		"request_id=a1b2c3", "principal=pin", "person_id=4", "device_id=2",
	} {
		if !strings.Contains(line, want) {
			t.Errorf("the line has no %s: %s", want, line)
		}
	}

	// An answer the module chose is not an error of ours: nothing is logged.
	out.Reset()
	_ = kit.Fail(ctx, log, kit.Refuse("You already spun this week."))
	_ = kit.Fail(ctx, log, fmt.Errorf("store: get chore: %w", store.ErrNotFound))
	if out.Len() != 0 {
		t.Errorf("an expected refusal was logged: %s", out.String())
	}

	// Outside a request there is nothing to add.
	out.Reset()
	kit.Log(t.Context(), log).Info("checked")
	if line := out.String(); strings.Contains(line, "request_id") || strings.Contains(line, "principal") {
		t.Errorf("a job's line claims a request: %s", line)
	}
}

func TestWhenGivesAStoreErrorTheModulesSentence(t *testing.T) {
	t.Parallel()
	taken := fmt.Errorf("store: create chore: %w", store.ErrConflict)
	got := kit.When(taken, store.ErrConflict, "There is already a job with that name.")
	if refused, ok := errors.AsType[home.Refused](got); !ok || refused.Msg != "There is already a job with that name." {
		t.Errorf("a conflict: %v", got)
	}
	if got := kit.When(taken, store.ErrReferenced, "Still in use."); !errors.Is(got, store.ErrConflict) {
		t.Errorf("another error was reworded: %v", got)
	}
	if got := kit.When(nil, store.ErrConflict, "x"); got != nil {
		t.Errorf("nil became %v", got)
	}
}

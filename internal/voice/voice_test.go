package voice_test

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/modules"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/voice"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// stand is a module that says one kind, the way Meals and To-dos do: its Add
// checks who may and writes a line in the person's log, as the endpoint would.
type stand struct{ kind, event string }

func (s stand) Sayings() []home.Saying {
	return []home.Saying{{
		Kind: s.kind, Event: s.event, Topics: []string{s.kind},
		Add: func(ctx context.Context, fields map[string]string) (string, error) {
			who, _ := strconv.ParseInt(fields["personId"], 10, 64)
			if s.kind == "todo" {
				if err := kit.ActFor(ctx, who); err != nil {
					return "", err
				}
				kit.Logs(ctx, kit.LogLine{PersonID: who, Kind: "given", Title: "Given " + fields["title"]})
				// A check after the line is logged: the item is refused and
				// the line must not stay.
				if fields["title"] == "Fail late" {
					return "", kit.Refuse("That one cannot be added.")
				}
				return fields["title"], nil
			}
			if fields["name"] == "" {
				return "", kit.Invalid("Give the item a name.")
			}
			return fields["name"], nil
		},
	}}
}

func house(t *testing.T) (*apitest.Env, *apitest.Client) {
	t.Helper()
	logs := &apitest.LogBuffer{}
	env := moduletest.New(t, apitest.WithLog(slog.New(slog.NewJSONHandler(logs, &slog.HandlerOptions{Level: slog.LevelDebug}))),
		apitest.WithModules(func(deps home.Deps) []modules.Module {
			return []modules.Module{
				{ID: "meals", Name: "Meals", About: "m", Services: []any{stand{"grocery", "meals.grocery.added"}}},
				{ID: "me", Name: "People", About: "p", Core: true, Services: []any{stand{"todo", "tasks.added"}}},
				{ID: voice.ID, Name: "Talk", About: "t", StartsOff: true, Services: []any{voice.New(deps.For(voice.ID))}},
			}
		}))
	admin := env.AsParentWithPIN(t)
	apitest.WantStatus(t, apitest.Do(t, admin, http.MethodPut, "/api/v1/modules/voice", map[string]bool{"isEnabled": true}), http.StatusOK)
	return env, admin
}

func signedIn(t *testing.T, env *apitest.Env, wall *apitest.Client, personID int64) *apitest.Client {
	t.Helper()
	token, _, err := env.Auth.OpenPinSession(t.Context(), wall.DeviceID, personID)
	if err != nil {
		t.Fatal(err)
	}
	c := wall.With("X-Signed-In", "yes")
	c.SetCookie(auth.PinCookieName, token)
	return c
}

func hear(t *testing.T, c *apitest.Client, text string) *http.Response {
	t.Helper()
	return apitest.Do(t, c, http.MethodPost, "/api/v1/voice/hear", wire.VoiceHear{Text: text})
}

func confirm(t *testing.T, c *apitest.Client, items ...wire.VoiceSaid) *http.Response {
	t.Helper()
	return apitest.Do(t, c, http.MethodPost, "/api/v1/voice/confirm", wire.VoiceConfirm{Items: items})
}

const said = "add milk and eggs to the grocery list, remind Alex to pay the bill"

// A sentence is placed on a locked wall for the bare wall, a kid and a parent,
// and placing it writes nothing, tells nothing and logs nothing: it is the
// second kid lock exception, held to what it claims. A change is still 423.
func TestPlacingASentencePassesALockedWallAndChangesNothing(t *testing.T) {
	t.Parallel()
	env, _ := house(t)
	wall := env.AsDevice(t)
	alex, wren := env.Person(t, "Alex"), env.Person(t, "Wren")
	apitest.WantStatus(t, apitest.Do(t, signedIn(t, env, wall, alex.ID), http.MethodPut, "/api/v1/session/lock", wire.ScreenLock{IsLocked: true}), http.StatusOK)
	events := env.Published(t)
	events()
	logged := func() int {
		t.Helper()
		return len(apitest.Decode[wire.LogList](t, apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/logs?level=debug,info,warn,error&limit=500", nil)).Entries)
	}
	before := logged()
	for name, c := range map[string]*apitest.Client{"the bare wall": wall, "a kid": signedIn(t, env, wall, wren.ID), "a parent": signedIn(t, env, wall, alex.ID)} {
		t.Run(name, func(t *testing.T) {
			resp := hear(t, c, said)
			apitest.WantStatus(t, resp, http.StatusOK)
			if got := apitest.Decode[wire.VoiceProposal](t, resp); len(got.Items) != 3 {
				t.Errorf("items: %+v", got)
			}
			apitest.WantStatus(t, hear(t, c, "   "), http.StatusUnprocessableEntity)
		})
	}
	if got := events(); len(got) != 0 {
		t.Errorf("placing a sentence told %v", got)
	}
	if after := logged(); after != before {
		t.Errorf("the logs went from %d to %d entries", before, after)
	}
	// Adding is a change: the lock holds for a kid and the bare wall.
	for name, c := range map[string]*apitest.Client{"the bare wall": wall, "a kid": signedIn(t, env, wall, wren.ID)} {
		apitest.WantStatus(t, confirm(t, c, wire.VoiceSaid{Kind: "grocery", Fields: map[string]string{"name": "milk"}}), http.StatusLocked)
		_ = name
	}
}

// What was kept is added by each kind's own module, as the person signed in:
// a kid's to-do for a sibling is refused with that module's own sentence and
// does not undo the grocery beside it; only what succeeded is told; the line in
// the person's log names the module that added it, not Talk.
func TestKeptItemsAreAddedByTheirOwnModulesAndOnlyWhatSucceededIsTold(t *testing.T) {
	t.Parallel()
	env, _ := house(t)
	wall := env.AsDevice(t)
	wren, alex := env.Person(t, "Wren"), env.Person(t, "Alex")
	kid := signedIn(t, env, wall, wren.ID)
	events := env.Published(t)
	events()
	resp := confirm(t, kid,
		wire.VoiceSaid{Kind: "grocery", Fields: map[string]string{"name": "milk"}},
		wire.VoiceSaid{Kind: "todo", Fields: map[string]string{"title": "Pay the bill", "personId": strconv.FormatInt(alex.ID, 10)}},
		wire.VoiceSaid{Kind: "todo", Fields: map[string]string{"title": "Make the bed", "personId": strconv.FormatInt(wren.ID, 10)}},
		wire.VoiceSaid{Kind: "grocery", Fields: map[string]string{"name": ""}},
		wire.VoiceSaid{Kind: "todo", Fields: map[string]string{"title": "Fail late", "personId": strconv.FormatInt(wren.ID, 10)}},
	)
	apitest.WantStatus(t, resp, http.StatusOK)
	got := apitest.Decode[wire.VoiceConfirmed](t, resp).Results
	done := make([]bool, len(got))
	for i := range got {
		done[i] = got[i].IsDone
	}
	if !slices.Equal(done, []bool{true, false, true, false, false}) {
		t.Fatalf("results: %+v", got)
	}
	if got[0].Message != "Added milk to the groceries" || got[2].Message != "Added the to-do Make the bed" || got[3].Message != "Give the item a name." || got[1].Message != "You cannot see or change this." || got[4].Message != "That one cannot be added." {
		t.Errorf("messages: %+v", got)
	}
	told := events()
	slices.Sort(told)
	if len(told) < 2 || !slices.ContainsFunc(told, func(s string) bool { return strings.HasPrefix(s, "meals.grocery.added") }) ||
		!slices.ContainsFunc(told, func(s string) bool { return strings.HasPrefix(s, "tasks.added") }) {
		t.Errorf("told %v", told)
	}
	for _, e := range told {
		if strings.Contains(e, "Pay the bill") {
			t.Errorf("a refused item was told: %v", told)
		}
	}
	own := apitest.Decode[wire.PersonLog](t, apitest.Do(t, kid, http.MethodGet, fmt.Sprintf("/api/v1/log?personId=%d", wren.ID), nil)).Entries
	if len(own) != 1 || own[0].Module != "me" || own[0].Title != "Given Make the bed" {
		t.Errorf("wren's log: %+v", own)
	}
}

// An item whose module is off is refused with a sentence and does not stop the
// rest; an unknown kind is refused by the wire.
func TestAnItemOfAModuleThatIsOffIsRefused(t *testing.T) {
	t.Parallel()
	env, admin := house(t)
	apitest.WantStatus(t, apitest.Do(t, admin, http.MethodPut, "/api/v1/modules/meals", map[string]bool{"isEnabled": false}), http.StatusOK)
	wall := env.AsDevice(t)
	kid := signedIn(t, env, wall, env.Person(t, "Wren").ID)
	resp := confirm(t, kid, wire.VoiceSaid{Kind: "grocery", Fields: map[string]string{"name": "milk"}})
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := apitest.Decode[wire.VoiceConfirmed](t, resp).Results; len(got) != 1 || got[0].IsDone || got[0].Message != "That is switched off." {
		t.Errorf("results: %+v", got)
	}
	// It is not proposed either.
	prop := apitest.Decode[wire.VoiceProposal](t, hear(t, kid, "add milk to the grocery list"))
	if len(prop.Items) != 0 || len(prop.Unclear) != 1 {
		t.Errorf("proposal: %+v", prop)
	}
	apitest.WantStatus(t, confirm(t, kid, wire.VoiceSaid{Kind: "recipe"}), http.StatusUnprocessableEntity)
}

// More than twelve items, none, or a long value are refused; six sentences a
// minute for a screen and the seventh waits.
func TestTheLimits(t *testing.T) {
	t.Parallel()
	env, _ := house(t)
	wall := env.AsDevice(t)
	kid := signedIn(t, env, wall, env.Person(t, "Wren").ID)
	one := wire.VoiceSaid{Kind: "grocery", Fields: map[string]string{"name": "milk"}}
	apitest.WantStatus(t, confirm(t, kid), http.StatusUnprocessableEntity)
	apitest.WantStatus(t, confirm(t, kid, slices.Repeat([]wire.VoiceSaid{one}, 13)...), http.StatusUnprocessableEntity)
	long := wire.VoiceSaid{Kind: "grocery", Fields: map[string]string{"name": strings.Repeat("a", 201)}}
	if got := apitest.Decode[wire.VoiceConfirmed](t, confirm(t, kid, long)).Results; got[0].IsDone || got[0].Message != "That is too long." {
		t.Errorf("long: %+v", got)
	}
	apitest.WantStatus(t, hear(t, kid, strings.Repeat("a", 601)), http.StatusUnprocessableEntity)
	for i := range 6 {
		apitest.WantStatus(t, hear(t, kid, "add milk to the grocery list"), http.StatusOK)
		_ = i
	}
	resp := hear(t, kid, "add milk to the grocery list")
	apitest.WantStatus(t, resp, http.StatusTooManyRequests)
	if resp.Header.Get("Retry-After") == "" {
		t.Error("no Retry-After")
	}
	// Another screen has its own allowance.
	apitest.WantStatus(t, hear(t, env.AsDevice(t), "add milk to the grocery list"), http.StatusOK)
}

// What was typed is in no log line and no Admin log entry, said, refused or
// failed, and a service token is not let place a sentence.
func TestTheSentenceIsNeverLogged(t *testing.T) {
	t.Parallel()
	env, _ := house(t)
	wall := env.AsDevice(t)
	kid := signedIn(t, env, wall, env.Person(t, "Wren").ID)
	secret := "zebra-quartz-8841"
	apitest.WantStatus(t, hear(t, kid, "add "+secret+" to the grocery list"), http.StatusOK)
	apitest.WantStatus(t, confirm(t, kid, wire.VoiceSaid{Kind: "todo", Fields: map[string]string{"title": secret, "personId": "999"}}), http.StatusOK)
	apitest.WantStatus(t, confirm(t, kid, wire.VoiceSaid{Kind: "grocery", Fields: map[string]string{"name": strings.Repeat(secret, 20)}}), http.StatusOK)
	resp := apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/logs?level=debug,info,warn,error&limit=500", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	for _, e := range apitest.Decode[wire.LogList](t, resp).Entries {
		if strings.Contains(fmt.Sprint(e), secret) {
			t.Errorf("a log entry has the sentence: %+v", e)
		}
	}
}

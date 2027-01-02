package projects_test

import (
	"bytes"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// keepCategory is a budget category of this month as a sync would have kept
// it, with an amount no test expects to find anywhere but Money.
func (w *world) keepCategory(t *testing.T, ref, name string) {
	t.Helper()
	err := store.Exec(t.Context(), w.ts.DB, "keep a budget row", `
		INSERT INTO money_categories (outside_ref, month, group_ref, group_name, name, hidden, budgeted_milli,
		  spent_milli, balance_milli, target_kind, target_milli, target_percent, sort_order, created_at, updated_at)
		VALUES ($1, '2026-12-01', 'g1', 'Home', $2, false, 0, 987650, 123450, '', 0, 0, 0, $3, $3)`,
		ref, name, apitest.Now)
	if err != nil {
		t.Fatal(err)
	}
}

// moneyDo links a project to a category (PUT) or drops the link (DELETE).
func moneyDo(t *testing.T, c *apitest.Client, method string, id int64, ref string) *http.Response {
	t.Helper()
	if method == http.MethodPut {
		return apitest.Do(t, c, method, fmt.Sprintf("/api/v1/projects/%d/money", id), wire.ProjectMoneyInput{Ref: ref})
	}
	return apitest.Do(t, c, method, fmt.Sprintf("/api/v1/projects/%d/money/%s", id, ref), nil)
}

// TestAParentLinksABudgetCategory is a parent setting, replacing and
// clearing a project's category: one at a time, a made-up category is not
// found, clearing one not linked is not found, and a template saved from
// the project carries none.
func TestAParentLinksABudgetCategory(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.keepCategory(t, "kitchen", "Kitchen")
	w.keepCategory(t, "trip", "Trip fund")
	p := w.make(t, "hosting", "Game night", "2027-02-06", true, w.parentID, w.kidID)
	if got := one(t, w.parent, p.ID).Money; got != nil {
		t.Fatalf("a new project has money %+v", got)
	}
	apitest.WantStatus(t, moneyDo(t, w.parent, http.MethodPut, p.ID, "never"), http.StatusNotFound)
	for _, ref := range []string{"kitchen", "trip"} {
		apitest.WantStatus(t, moneyDo(t, w.parent, http.MethodPut, p.ID, ref), http.StatusNoContent)
		if got := one(t, w.parent, p.ID).Money; got == nil || *got != (wire.ProjectMoney{Ref: ref}) {
			t.Fatalf("after linking %s: money %+v", ref, got)
		}
	}

	resp := apitest.Do(t, w.parent, http.MethodPost, fmt.Sprintf("/api/v1/projects/%d/template", p.ID),
		wire.ProjectTemplateSave{Name: "Our game night"})
	apitest.WantStatus(t, resp, http.StatusCreated)
	tp := apitest.Decode[wire.ProjectTemplate](t, resp)
	resp = apitest.Do(t, w.parent, http.MethodPost, "/api/v1/projects", wire.ProjectNew{TemplateID: tp.ID, Name: "Next one", IsForEveryone: true})
	apitest.WantStatus(t, resp, http.StatusCreated)
	if got := apitest.Decode[wire.Project](t, resp); got.Money != nil {
		t.Errorf("a project from the template has money %+v", got.Money)
	}

	apitest.WantStatus(t, moneyDo(t, w.parent, http.MethodDelete, p.ID, "kitchen"), http.StatusNotFound)
	apitest.WantStatus(t, moneyDo(t, w.parent, http.MethodDelete, p.ID, "trip"), http.StatusNoContent)
	if got := one(t, w.parent, p.ID).Money; got != nil {
		t.Fatalf("after clearing: money %+v", got)
	}
	apitest.WantStatus(t, moneyDo(t, w.parent, http.MethodDelete, p.ID, "trip"), http.StatusNotFound)
}

// TestABudgetLinkIsAParentsAlone is everyone but a parent: each reads the
// list as the same bytes as a project with no link, and none may set or
// clear one.
func TestABudgetLinkIsAParentsAlone(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.keepCategory(t, "kitchen", "Kitchen")
	p := w.make(t, "hosting", "Game night", "2027-02-06", true, w.parentID, w.kidID)
	readers := []struct {
		who string
		c   *apitest.Client
	}{
		{"kid", w.kid},
		{"other kid", w.ts.AsPerson(t, w.ts.Person(t, "Wren").ID)},
		{"wall", w.wall},
		{"read token", w.ts.AsService(t, auth.ScopeRead)},
		{"write token", w.ts.AsService(t, auth.ScopeWrite)},
	}
	before := make([][]byte, len(readers))
	for i, r := range readers {
		before[i] = rawProjects(t, r.c)
	}
	apitest.WantStatus(t, moneyDo(t, w.parent, http.MethodPut, p.ID, "kitchen"), http.StatusNoContent)
	for i, r := range readers {
		t.Run(r.who, func(t *testing.T) {
			after := rawProjects(t, r.c)
			if !bytes.Equal(after, before[i]) {
				t.Errorf("a link changed what they read:\n%s\n%s", after, before[i])
			}
			for _, leak := range []string{"kitchen", "Kitchen", "money", "987650", "123450"} {
				if leaks(string(after), leak) {
					t.Errorf("their list holds %q: %s", leak, after)
				}
			}
			for _, method := range []string{http.MethodPut, http.MethodDelete} {
				resp := moneyDo(t, r.c, method, p.ID, "kitchen")
				apitest.WantStatus(t, resp, http.StatusForbidden)
				body, err := io.ReadAll(resp.Body)
				if err != nil {
					t.Fatal(err)
				}
				for _, leak := range []string{"Kitchen", "987650", "123450"} {
					if leaks(string(body), leak) {
						t.Errorf("%s refusal holds %q: %s", method, leak, body)
					}
				}
			}
		})
	}
	if got := one(t, w.parent, p.ID).Money; got == nil || got.Ref != "kitchen" {
		t.Errorf("the link is %+v after the refusals", got)
	}
}

// TestABudgetLinkTellsWhatAChangeTells is setting and clearing a link: each
// publishes just what renaming the project does, so nothing on the bus says
// a link moved.
func TestABudgetLinkTellsWhatAChangeTells(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.keepCategory(t, "kitchen", "Kitchen")
	p := w.make(t, "hosting", "Game night", "2027-02-06", true, w.parentID, w.kidID)
	heard := w.ts.Published(t)
	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPatch, projectPath(p.ID), wire.ProjectChange{Name: new("Games")}), http.StatusOK)
	change := heard()
	for _, method := range []string{http.MethodPut, http.MethodDelete} {
		apitest.WantStatus(t, moneyDo(t, w.parent, method, p.ID, "kitchen"), http.StatusNoContent)
		if got := heard(); len(change) != 1 || !slices.Equal(got, change) {
			t.Fatalf("%s told %q, a change tells %q", method, got, change)
		}
	}
}

// TestAGoneCategoryIsShownToBeCleared is a linked category the budget no
// longer has: the parent is sent the ref marked gone and can still clear
// it, the kid still nothing, an over project takes no change, and no log
// line holds a name or an amount (a ref is in a request's path, as on
// Money's own route).
func TestAGoneCategoryIsShownToBeCleared(t *testing.T) {
	t.Parallel()
	var logged apitest.LogBuffer
	w := newWorld(t, apitest.WithLog(slog.New(slog.NewTextHandler(&logged, &slog.HandlerOptions{Level: slog.LevelDebug}))))
	w.keepCategory(t, "kitchen", "Kitchen")
	w.keepCategory(t, "trip", "Trip fund")
	p := w.make(t, "hosting", "Game night", "2027-02-06", true, w.parentID, w.kidID)
	q := w.make(t, "hosting", "Movie night", "2027-02-13", true, w.parentID, w.kidID)
	kidBefore := rawProjects(t, w.kid)
	for _, id := range []int64{p.ID, q.ID} {
		apitest.WantStatus(t, moneyDo(t, w.parent, http.MethodPut, id, "kitchen"), http.StatusNoContent)
	}
	if err := store.Exec(t.Context(), w.ts.DB, "drop a budget row", `DELETE FROM money_categories WHERE outside_ref = 'kitchen'`); err != nil {
		t.Fatal(err)
	}
	if got := one(t, w.parent, p.ID).Money; got == nil || *got != (wire.ProjectMoney{Ref: "kitchen", IsGone: true}) {
		t.Fatalf("a gone category reads %+v", got)
	}
	if got := rawProjects(t, w.kid); !bytes.Equal(got, kidBefore) {
		t.Errorf("a gone link changed what the kid reads:\n%s\n%s", got, kidBefore)
	}
	apitest.WantStatus(t, moneyDo(t, w.parent, http.MethodPut, p.ID, "kitchen"), http.StatusNotFound)
	apitest.WantStatus(t, moneyDo(t, w.parent, http.MethodDelete, p.ID, "kitchen"), http.StatusNoContent)
	if got := one(t, w.parent, p.ID).Money; got != nil {
		t.Fatalf("after clearing a gone one: money %+v", got)
	}

	apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, statePath(q.ID), wire.ProjectState{State: "over"}), http.StatusOK)
	apitest.WantStatus(t, moneyDo(t, w.parent, http.MethodPut, q.ID, "trip"), http.StatusConflict)
	apitest.WantStatus(t, moneyDo(t, w.parent, http.MethodDelete, q.ID, "kitchen"), http.StatusConflict)
	for _, leak := range []string{"Kitchen", "Trip fund", "987650", "123450"} {
		if s := logged.String(); leaks(s, leak) {
			t.Errorf("a log line holds %q: %s", leak, s)
		}
	}
}

// leaks reports whether text holds leak. The names are plain substring
// checks. A number is a stored amount in milliunits, and it leaks in any form
// a log or an answer could carry it (987650, the cents 98765, 987.65), each
// standing on its own: a log is full of hex ids and nanosecond counts where a
// short run of digits turns up by chance.
func leaks(text, leak string) bool {
	n, err := strconv.ParseInt(leak, 10, 64)
	if err != nil {
		return strings.Contains(text, leak)
	}
	return apitest.HoldsAmount(text, n) || apitest.HoldsValue(text, strconv.FormatInt(n/10, 10))
}

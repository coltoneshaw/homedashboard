package contacts_test

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// project makes a project from the hosting template as the parent, for
// the whole family, with Alex and Fi on it.
func (w *world) project(t *testing.T, name, day string) wire.Project {
	t.Helper()
	resp := apitest.Do(t, w.parent(), http.MethodGet, "/api/v1/projects/templates", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	var hosting int64
	for _, tp := range apitest.Decode[wire.ProjectTemplates](t, resp).Templates {
		if tp.Key != nil && *tp.Key == "hosting" {
			hosting = tp.ID
		}
	}
	in := wire.ProjectNew{
		TemplateID: hosting, Name: name, IsForEveryone: true,
		PersonIDs: []int64{w.ts.Person(t, "Alex").ID, w.fi},
	}
	if day != "" {
		in.Day = &day
	}
	resp = apitest.Do(t, w.parent(), http.MethodPost, "/api/v1/projects", in)
	apitest.WantStatus(t, resp, http.StatusCreated)
	return apitest.Decode[wire.Project](t, resp)
}

// guestDo adds a guest to a project (POST) or takes one off (DELETE).
func guestDo(t *testing.T, c *apitest.Client, method string, projectID, contactID int64) *http.Response {
	t.Helper()
	if method == http.MethodPost {
		return apitest.Do(t, c, method, fmt.Sprintf("/api/v1/projects/%d/guests", projectID), wire.ProjectGuestInput{ContactID: contactID})
	}
	return apitest.Do(t, c, method, fmt.Sprintf("/api/v1/projects/%d/guests/%d", projectID, contactID), nil)
}

// raw is the body the reader gets, with its status.
func raw(t *testing.T, c *apitest.Client, path string) (body []byte, status int) {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, path, nil)
	defer func() { _ = resp.Body.Close() }()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return b, resp.StatusCode
}

// guestsOf is the guests of a project as the parent gets it in the list.
func (w *world) guestsOf(t *testing.T, c *apitest.Client, id int64) []wire.ProjectGuest {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, "/api/v1/projects", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	for _, p := range apitest.Decode[wire.Projects](t, resp).Projects {
		if p.ID == id {
			return p.Guests
		}
	}
	t.Fatalf("project %d is not listed", id)
	return nil
}

func (w *world) hide(t *testing.T, thing string) {
	t.Helper()
	apitest.WantStatus(t, apitest.Do(t, w.parent(), http.MethodPut, "/api/v1/visibility/"+thing,
		wire.VisibilityInput{Audience: "parents"}), http.StatusOK)
}

// TestWhoSeesAGuest is every reader on both sides of the link, for an open
// contact, a parents-only one, the module kept to the parents, and the mark
// flipped either way after the link: a reader who may not read the contact
// gets no byte of it in a project, and the same rule decides both sides.
func TestWhoSeesAGuest(t *testing.T) {
	t.Parallel()
	states := []struct {
		name          string
		marked        bool
		allKept       bool
		flipTo        *bool
		othersSeeRose bool
	}{
		{"open", false, false, nil, true},
		{"marked", true, false, nil, false},
		{"the module kept to parents", false, true, nil, false},
		{"marked after the link", false, false, ptr(true), false},
		{"opened after the link", true, false, ptr(false), true},
	}
	for _, st := range states {
		t.Run(st.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t)
			rose := w.add(t, wire.PeopleContactInput{Name: "Rosalind", IsParentsOnly: st.marked})
			p := w.project(t, "Cookout", "2027-03-20")
			apitest.WantStatus(t, guestDo(t, w.parent(), http.MethodPost, p.ID, rose.ID), http.StatusNoContent)
			if st.flipTo != nil {
				apitest.WantStatus(t, apitest.Do(t, w.parent(), http.MethodPatch, fmt.Sprintf("/api/v1/contacts/%d", rose.ID),
					wire.PeopleContactChange{IsParentsOnly: st.flipTo}), http.StatusOK)
			}
			if st.allKept {
				w.hide(t, "contacts.all")
			}
			readers := map[string]*apitest.Client{"kid locked wall": w.ts.AsLockedWall(t)}
			for who, c := range w.readers {
				readers[who] = c
			}
			for who, c := range readers {
				contact, contactStatus := raw(t, c, fmt.Sprintf("/api/v1/contacts/%d", rose.ID))
				seesRose := contactStatus == http.StatusOK
				isParent := who == "parent" || who == "admin token"
				if want := isParent || st.othersSeeRose; seesRose != want {
					t.Errorf("%s reads the contact: %d, want seen %v", who, contactStatus, want)
				}
				projects, status := raw(t, c, "/api/v1/projects")
				if status != http.StatusOK {
					if bytes.Contains(projects, []byte("Rosalind")) {
						t.Errorf("%s's refusal names the guest: %s", who, projects)
					}
					continue
				}
				named := bytes.Contains(projects, []byte(`"name":"Rosalind"`))
				if named != seesRose {
					t.Errorf("%s gets the guest in the project %v, reads the contact %v: %s", who, named, seesRose, projects)
				}
				if !seesRose && (bytes.Contains(projects, []byte("Rosalind")) || bytes.Contains(projects, []byte(`"guests"`))) {
					t.Errorf("%s gets a trace of a guest it may not see: %s", who, projects)
				}
				if seesRose && !bytes.Contains(contact, []byte(`"name":"Cookout"`)) {
					t.Errorf("%s reads the contact without its project: %s", who, contact)
				}
			}
		})
	}
}

// TestAContactShowsOnlyProjectsTheReaderSees is the other side: a project
// kept to the parents is not on the contact for anyone else, and what is
// sent of a project is its name, day, state and page, the going first.
func TestAContactShowsOnlyProjectsTheReaderSees(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	rose := w.add(t, wire.PeopleContactInput{Name: "Rosalind"})
	open := w.project(t, "Cookout", "2027-03-20")
	kept := w.project(t, "Surprise party", "2027-03-15")
	past := w.project(t, "Brunch", "")
	for _, p := range []int64{open.ID, kept.ID, past.ID} {
		apitest.WantStatus(t, guestDo(t, w.parent(), http.MethodPost, p, rose.ID), http.StatusNoContent)
	}
	apitest.WantStatus(t, apitest.Do(t, w.parent(), http.MethodPut, fmt.Sprintf("/api/v1/projects/%d/state", past.ID),
		wire.ProjectState{State: "over"}), http.StatusOK)
	w.hide(t, fmt.Sprintf("projects.%d", kept.ID))

	cases := []struct {
		who  string
		want []string
	}{
		{"parent", []string{"Surprise party", "Cookout", "Brunch"}},
		{"admin token", []string{"Surprise party", "Cookout", "Brunch"}},
		{"kid", []string{"Cookout", "Brunch"}},
		{"bare wall", []string{"Cookout", "Brunch"}},
	}
	for _, c := range cases {
		resp := apitest.Do(t, w.readers[c.who], http.MethodGet, fmt.Sprintf("/api/v1/contacts/%d", rose.ID), nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		got := apitest.Decode[wire.PeopleContact](t, resp)
		var names []string
		for _, p := range got.Projects {
			names = append(names, p.Name)
		}
		if !slices.Equal(names, c.want) {
			t.Errorf("%s reads projects %q, want %q", c.who, names, c.want)
		}
		for _, p := range got.Projects {
			switch p.Name {
			case "Cookout":
				if p.Day == nil || *p.Day != "2027-03-20" || p.IsOver || !strings.HasPrefix(p.Page, "/") || p.ProjectID != open.ID {
					t.Errorf("%s reads %+v", c.who, p)
				}
			case "Brunch":
				if p.Day != nil || !p.IsOver {
					t.Errorf("%s reads %+v", c.who, p)
				}
			}
		}
	}
	list, _ := raw(t, w.readers["parent"], "/api/v1/contacts")
	if bytes.Contains(list, []byte("Cookout")) {
		t.Errorf("the contact list carries projects: %s", list)
	}
}

// TestAParentAddsGuests is the writes: only a parent adds and takes off, a
// second add is one, a contact not there is a 404, the 41st is refused, an
// over project takes no change, and a guest is never a person on it.
func TestAParentAddsGuests(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	rose := w.add(t, wire.PeopleContactInput{Name: "Rosalind"})
	ray := w.add(t, wire.PeopleContactInput{Name: "Raymond", IsParentsOnly: true})
	p := w.project(t, "Cookout", "2027-03-20")

	for who, c := range w.readers {
		if who == "parent" || who == "admin token" {
			continue
		}
		for _, m := range []string{http.MethodPost, http.MethodDelete} {
			if got := guestDo(t, c, m, p.ID, rose.ID).StatusCode; got != http.StatusForbidden {
				t.Errorf("%s %s a guest: %d, want 403", who, m, got)
			}
		}
	}
	locked := w.ts.AsLockedWall(t)
	if got := guestDo(t, locked, http.MethodPost, p.ID, rose.ID).StatusCode; got != http.StatusForbidden {
		t.Errorf("a locked wall adds a guest: %d, want 403", got)
	}

	for _, id := range []int64{rose.ID, ray.ID, rose.ID} {
		apitest.WantStatus(t, guestDo(t, w.parent(), http.MethodPost, p.ID, id), http.StatusNoContent)
	}
	got := w.guestsOf(t, w.parent(), p.ID)
	want := []wire.ProjectGuest{{ContactID: rose.ID, Name: "Rosalind"}, {ContactID: ray.ID, Name: "Raymond"}}
	if !slices.Equal(got, want) {
		t.Fatalf("guests %+v, want %+v", got, want)
	}
	resp := apitest.Do(t, w.parent(), http.MethodGet, "/api/v1/projects", nil)
	for _, pr := range apitest.Decode[wire.Projects](t, resp).Projects {
		if pr.ID == p.ID && !slices.Equal(pr.PersonIDs, p.PersonIDs) {
			t.Errorf("a guest is a person on the project: %v", pr.PersonIDs)
		}
	}

	missing := rose.ID + ray.ID + 1000
	for _, m := range []string{http.MethodPost, http.MethodDelete} {
		apitest.WantStatus(t, guestDo(t, w.parent(), m, p.ID, missing), http.StatusNotFound)
		apitest.WantStatus(t, guestDo(t, w.parent(), m, p.ID+1000, rose.ID), http.StatusNotFound)
	}

	apitest.WantStatus(t, guestDo(t, w.parent(), http.MethodDelete, p.ID, ray.ID), http.StatusNoContent)
	apitest.WantStatus(t, guestDo(t, w.parent(), http.MethodDelete, p.ID, ray.ID), http.StatusNotFound)

	for i := len(w.guestsOf(t, w.parent(), p.ID)); i < 40; i++ {
		c := w.add(t, wire.PeopleContactInput{Name: fmt.Sprintf("Guest %d", i)})
		apitest.WantStatus(t, guestDo(t, w.parent(), http.MethodPost, p.ID, c.ID), http.StatusNoContent)
	}
	apitest.WantStatus(t, guestDo(t, w.parent(), http.MethodPost, p.ID, ray.ID), http.StatusConflict)
	apitest.WantStatus(t, guestDo(t, w.parent(), http.MethodPost, p.ID, rose.ID), http.StatusNoContent)

	apitest.WantStatus(t, apitest.Do(t, w.parent(), http.MethodPut, fmt.Sprintf("/api/v1/projects/%d/state", p.ID),
		wire.ProjectState{State: "over"}), http.StatusOK)
	apitest.WantStatus(t, guestDo(t, w.parent(), http.MethodDelete, p.ID, rose.ID), http.StatusConflict)
	if got := len(w.guestsOf(t, w.parent(), p.ID)); got != 40 {
		t.Errorf("an over project keeps %d guests, want 40", got)
	}
}

// TestAGuestTellsAndLogsNoName is what a guest change tells and logs: the
// project's change and the contacts topic, the contact's removal also the
// projects topic, and never the contact's name in an event or a line of the
// projects log.
// Removing the contact takes it off every project.
func TestAGuestTellsAndLogsNoName(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	rose := w.add(t, wire.PeopleContactInput{Name: "Rosalind", IsParentsOnly: true})
	p := w.project(t, "Cookout", "2027-03-20")
	heard := w.ts.Published(t)
	for _, m := range []string{http.MethodPost, http.MethodDelete, http.MethodPost} {
		apitest.WantStatus(t, guestDo(t, w.parent(), m, p.ID, rose.ID), http.StatusNoContent)
		if got := heard(); !slices.Equal(got, []string{"projects.changed: projects,contacts"}) {
			t.Errorf("%s told %q", m, got)
		}
	}
	apitest.WantStatus(t, apitest.Do(t, w.parent(), http.MethodDelete, fmt.Sprintf("/api/v1/contacts/%d", rose.ID), nil), http.StatusNoContent)
	told := heard()
	if len(told) != 1 || !strings.HasSuffix(told[0], ",projects") {
		t.Errorf("removing the contact told %q", told)
	}
	if got := w.guestsOf(t, w.parent(), p.ID); len(got) != 0 {
		t.Errorf("a removed contact is still a guest: %+v", got)
	}
	logs, _ := raw(t, w.parent(), "/api/v1/logs?source=api&module=projects")
	if !bytes.Contains(logs, []byte("link-project-guest")) || bytes.Contains(logs, []byte("Rosalind")) {
		t.Errorf("the projects log lacks the change or names the contact: %s", logs)
	}
}

// TestSeenContactsCannotTellHiddenFromMissing is the seam itself, asked as
// the kid: a contact hidden from them and one never made come back the
// same, at the same cost, with the name and nothing else.
func TestSeenContactsCannotTellHiddenFromMissing(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	shown := w.add(t, wire.PeopleContactInput{Name: "Rosalind", Who: ptr("Mom's mom")})
	hidden := w.add(t, wire.PeopleContactInput{Name: "Raymond", IsParentsOnly: true})
	seer := w.ts.Src.ContactSeer
	if seer == nil {
		t.Fatal("no contact seer")
	}
	kid := auth.With(t.Context(), auth.Identity{Principal: auth.Principal{
		Kind: auth.KindPIN, DeviceID: 1, PersonID: w.fi, Role: auth.RoleKid,
	}})
	ask := func(id int64) ([]home.SeenContact, int64) {
		t.Helper()
		at := w.ts.DB.Statements()
		got, err := seer.SeenContacts(kid, []int64{shown.ID, id, shown.ID})
		if err != nil {
			t.Fatal(err)
		}
		return got, w.ts.DB.Statements() - at
	}
	hiddenGot, hiddenCost := ask(hidden.ID)
	missingGot, missingCost := ask(hidden.ID + 1000)
	want := []home.SeenContact{{ID: shown.ID, Name: "Rosalind"}}
	if !slices.Equal(hiddenGot, want) || !slices.Equal(missingGot, want) {
		t.Errorf("hidden gives %+v, missing gives %+v, want both %+v", hiddenGot, missingGot, want)
	}
	if hiddenCost != missingCost {
		t.Errorf("hidden costs %d statements, missing %d", hiddenCost, missingCost)
	}
	if got, err := seer.SeenContacts(t.Context(), []int64{shown.ID}); err != nil || len(got) != 0 {
		t.Errorf("no one signed in sees %+v, %v", got, err)
	}
}

// TestGuestsWithContactsOff is the module switched off: a project sends no
// guest and takes none, and turning it back on brings the guest back.
func TestGuestsWithContactsOff(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	rose := w.add(t, wire.PeopleContactInput{Name: "Rosalind"})
	p := w.project(t, "Cookout", "2027-03-20")
	apitest.WantStatus(t, guestDo(t, w.parent(), http.MethodPost, p.ID, rose.ID), http.StatusNoContent)
	toggle := func(on bool) {
		apitest.WantStatus(t, apitest.Do(t, w.parent(), http.MethodPut, "/api/v1/modules/contacts",
			map[string]bool{"isEnabled": on}), http.StatusOK)
	}
	toggle(false)
	if got := w.guestsOf(t, w.parent(), p.ID); len(got) != 0 {
		t.Errorf("with contacts off a project sends guests %+v", got)
	}
	apitest.WantStatus(t, guestDo(t, w.parent(), http.MethodPost, p.ID, rose.ID), http.StatusNotFound)
	toggle(true)
	if got := w.guestsOf(t, w.parent(), p.ID); len(got) != 1 {
		t.Errorf("with contacts back on the guests are %+v", got)
	}
}

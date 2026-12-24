package calendar

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/worker"
)

// LeaveNotice is the notice type of a time-to-leave alert. A tile that
// carries it lists it in its notices.
const LeaveNotice = ID + ".leave"

// leaveEvery is how often the job looks for someone who should leave.
const leaveEvery = time.Minute

// What a parent may set for the alert, and what it is when unset.
const (
	leaveMinutesDefault = 30
	leaveMinutesLeast   = 5
	leaveMinutesMost    = 180
)

// How much of an event's words go into a notice: the notice's title holds
// 120 characters and its detail 300.
const (
	leaveTitleMost = 100
	leavePlaceMost = 200
)

// Settings are the calendar's own, kept in its module settings. The screens
// keep other keys in the same object; they are not the server's to read.
type Settings struct {
	// LeaveAlert turns the time-to-leave alert on.
	LeaveAlert bool `json:"leaveAlert"`
	// LeaveMinutes is how long before an event's start the alert goes up.
	LeaveMinutes int `json:"leaveMinutes"`
}

// defaultSettings is the alert off, and half an hour when it is turned on.
func defaultSettings() Settings { return Settings{LeaveMinutes: leaveMinutesDefault} }

// Valid puts minutes outside 5 to 180 back to the default.
func (s Settings) Valid() Settings {
	if s.LeaveMinutes < leaveMinutesLeast || s.LeaveMinutes > leaveMinutesMost {
		s.LeaveMinutes = leaveMinutesDefault
	}
	return s
}

// Jobs are what the calendar does by itself. Reading Google is the
// integration's Sync, which the platform runs.
func (s *Service) Jobs() []worker.Job {
	return []worker.Job{{Name: LeaveNotice, Every: leaveEvery, Run: s.Leave}}
}

// leaveAlert is one alert that is due now.
type leaveAlert struct {
	subject  string
	start    time.Time
	title    string
	detail   string
	personID *int64
	parents  bool
}

// said is what the alert says and to whom, as one hash: a notice that is up
// saying anything else is taken down and raised again.
func (a *leaveAlert) said() string {
	person := int64(0)
	if a.personID != nil {
		person = *a.personID
	}
	sum := sha256.Sum256(fmt.Appendf(nil, "%q %q %d %t", a.title, a.detail, person, a.parents))
	return hex.EncodeToString(sum[:])
}

// Leave raises the time-to-leave alerts that are due: for a timed event
// with a place, from LeaveMinutes before its start until it starts. Each is
// raised once, urgent, and goes when the event starts. One whose event was
// removed, moved or hidden before it started is taken down. With the alert
// off nothing is raised, and what was up is taken down.
//
// The notice goes to exactly who may see the event, or fewer: everyone when
// the wall with nobody signed in may see it, else the parents. A calendar
// that shows only its times never alerts. Its words are as the wall shows
// them: a health event is "Appointment", with no place.
func (s *Service) Leave(ctx context.Context) error {
	set, err := kit.Settings(ctx, s.deps.DB, ID, defaultSettings())
	if err != nil {
		return fmt.Errorf("calendar: leave: %w", err)
	}
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return fmt.Errorf("calendar: leave: %w", err)
	}
	var due []leaveAlert
	if set.LeaveAlert {
		if due, err = s.dueLeaves(ctx, local, time.Duration(set.LeaveMinutes)*time.Minute); err != nil {
			return fmt.Errorf("calendar: leave: %w", err)
		}
	}
	gone, err := s.dropStaleLeaves(ctx, local.Now, due)
	if err != nil {
		return fmt.Errorf("calendar: leave: %w", err)
	}
	raised := 0
	for i := range due {
		won, err := s.raiseLeave(ctx, local.Now, &due[i])
		if err != nil {
			return fmt.Errorf("calendar: leave: %w", err)
		}
		if won {
			raised++
		}
	}
	// It runs every minute, so it says what it did only when it did
	// something; and counts only, never a title or a place.
	if raised+gone == 0 {
		return nil
	}
	return kit.Record(ctx, s.deps, kit.Entry{
		Module: ID, Kind: "leave", Title: "Said it is time to leave", Started: local.Now,
		Facts: []kit.Fact{kit.Count("raised", raised), kit.Count("taken down", gone)},
	})
}

// dueLeaves is every alert due now: the events that start within the next
// lead minutes, as each audience sees them merged.
func (s *Service) dueLeaves(ctx context.Context, local home.Local, lead time.Duration) ([]leaveAlert, error) {
	// The list's end is open and Postgres keeps microseconds, so it reads a
	// minute past the last start that is due and leaves that minute out here.
	last := local.Now.Add(lead)
	kept, err := s.listShownEvents(ctx, local.Now, last.Add(time.Minute))
	if err != nil {
		return nil, err
	}
	wall, err := kit.SeesAs(ctx, s.deps.DB, auth.Principal{Kind: auth.KindDevice})
	if err != nil {
		return nil, err
	}
	people, err := s.deps.DB.PeopleList(ctx, true)
	if err != nil {
		return nil, err
	}
	active := make(map[int64]bool, len(people))
	for i := range people {
		active[people[i].ID] = true
	}
	placed := map[int64]bool{}
	var forWall, forParents []home.Event
	for i := range kept {
		e := &kept[i]
		if e.AllDay || !e.StartsAt.After(local.Now) || e.StartsAt.After(last) {
			continue
		}
		placed[e.ID] = e.Shows == showsEverything && oneLine(e.Location, leavePlaceMost) != ""
		one := shown(e, local)
		forParents = append(forParents, one)
		if wall.Can(true, feedThing(e.FeedID), feedsThing) {
			forWall = append(forWall, one)
		}
	}
	forWall, forParents = mergeSame(forWall), mergeSame(forParents)
	everyone := make(map[sameKey]bool, len(forWall))
	var out []leaveAlert
	for i := range forWall {
		everyone[keyOf(&forWall[i])] = true
		if a, ok := leaveOf(&forWall[i], placed, active); ok {
			out = append(out, a)
		}
	}
	for i := range forParents {
		if everyone[keyOf(&forParents[i])] {
			continue
		}
		if a, ok := leaveOf(&forParents[i], placed, active); ok {
			a.parents = true
			out = append(out, a)
		}
	}
	return out, nil
}

// leaveOf is the alert for an event as one audience sees it, and whether it
// has one: not when it shows only its times, when none of its copies has a
// place, or when everyone it involves has left the family.
func leaveOf(e *home.Event, placed, active map[int64]bool) (leaveAlert, bool) {
	if e.Masked || !slices.ContainsFunc(e.Sources, func(f home.EventFeed) bool { return placed[f.EntryID] }) {
		return leaveAlert{}, false
	}
	involved := slices.DeleteFunc(slices.Clone(e.PersonIDs), func(id int64) bool { return !active[id] })
	if len(e.PersonIDs) > 0 && len(involved) == 0 && !e.Family {
		return leaveAlert{}, false
	}
	first := e.Sources[0].EntryID
	for _, f := range e.Sources {
		first = min(first, f.EntryID)
	}
	a := leaveAlert{
		subject: "event-" + strconv.FormatInt(first, 10) + "-" + strconv.FormatInt(e.Start.Unix(), 10),
		start:   e.Start,
		title:   "Time to leave for " + oneLine(e.Title, leaveTitleMost),
		detail:  "Starts " + dates.TimeOf(e.Start).Spoken(),
	}
	if place := oneLine(e.Location, leavePlaceMost); place != "" {
		a.detail = place + ", starts " + dates.TimeOf(e.Start).Spoken()
	}
	if len(involved) == 1 {
		a.personID = &involved[0]
	}
	return a, true
}

// raiseLeave raises one alert unless it was raised before, and says whether
// this call raised it. The row is claimed first, so two runs at once raise
// it once; a raise that fails gives the claim back, for the next run.
func (s *Service) raiseLeave(ctx context.Context, now time.Time, a *leaveAlert) (bool, error) {
	won, err := claimLeave(ctx, s.deps.DB, a.subject, a.said(), a.start, now)
	if err != nil || !won {
		return false, err
	}
	p := store.NoticeParams{
		Type: LeaveNotice, Subject: a.subject, Level: "urgent", PersonID: a.personID,
		Title: a.title, Detail: a.detail, ExpiresAt: &a.start,
	}
	var opts []kit.RaiseOption
	if a.parents {
		opts = append(opts, kit.ForParents())
	}
	if _, err := kit.Raise(ctx, s.deps, p, opts...); err != nil {
		if back := deleteLeave(ctx, s.deps.DB, a.subject); back != nil {
			return false, fmt.Errorf("%w (and the claim stays: %w)", err, back)
		}
		return false, err
	}
	return true, nil
}

// dropStaleLeaves takes down every alert that is up for an event that has
// not started but is no longer due as it was raised: removed, moved,
// hidden, shown to fewer people, marked health, or the alert turned off.
// One that is still due but says something else is raised again by the
// caller. It forgets alerts a day after their start. It says how many it
// took down.
func (s *Service) dropStaleLeaves(ctx context.Context, now time.Time, due []leaveAlert) (int, error) {
	if err := forgetLeaves(ctx, s.deps.DB, now.Add(-24*time.Hour)); err != nil {
		return 0, err
	}
	live, err := listLiveLeaves(ctx, s.deps.DB, now)
	if err != nil {
		return 0, err
	}
	gone := 0
	for _, up := range live {
		if slices.ContainsFunc(due, func(a leaveAlert) bool { return a.subject == up.Subject && a.said() == up.SaidHash }) {
			continue
		}
		if err := kit.Clear(ctx, s.deps, LeaveNotice, up.Subject); err != nil {
			return gone, err
		}
		if err := deleteLeave(ctx, s.deps.DB, up.Subject); err != nil {
			return gone, err
		}
		gone++
	}
	return gone, nil
}

// oneLine is a calendar's words as one line a person reads in a notice:
// control and format characters (line ends, NUL, bidi overrides, zero
// width) are dropped, runs of spaces are one, and it is clipped.
func oneLine(words string, most int) string {
	words = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return ' '
		}
		return r
	}, words)
	return strings.TrimSpace(outside.Clip(strings.Join(strings.Fields(words), " "), most))
}

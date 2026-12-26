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

// leavePushLine is all a phone is told of a time-to-leave alert.
const leavePushLine = "Time to leave"

// PushLines is what a phone is told of the calendar's notices.
func (s *Service) PushLines() []home.PushLine {
	return []home.PushLine{{Type: LeaveNotice, Line: leavePushLine}}
}

// leaveEvery is how often the job looks for someone who should leave.
const leaveEvery = time.Minute

// leaveFresh is how lately a calendar must have been read for its events to
// alert: three missed reads in a row, and what is kept may no longer be
// where or when the event is, so the family is not sent out on it. A
// calendar with no account that was never read is kept here, so its events
// are always current and it alerts; one that was read and lost its account
// was disconnected, and what it kept is stale.
const leaveFresh = 3 * syncEvery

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
	// people is who the alert is for when its calendar is given to named
	// people: sorted, active, and the parents as well. Empty otherwise.
	people []int64
}

// said is what the alert says and to whom, as one hash: a notice that is up
// saying anything else is put up again as it now is.
func (a *leaveAlert) said() string {
	person := int64(0)
	if a.personID != nil {
		person = *a.personID
	}
	sum := sha256.Sum256(fmt.Appendf(nil, "%q %q %d %t %v", a.title, a.detail, person, a.parents, a.people))
	return hex.EncodeToString(sum[:])
}

// audience is who the alert's notice is for, in the store's words.
func (a *leaveAlert) audience() string {
	switch {
	case a.parents:
		return store.AudienceParents
	case len(a.people) > 0:
		return store.AudiencePeople
	}
	return store.AudienceEveryone
}

// isFor says whether a notice that is up is for the audience and people of
// this alert, so a change of readers is a clear and a raise.
func (a *leaveAlert) isFor(n *store.Notice) bool {
	return n.Audience == a.audience() && slices.Equal(n.People, a.people)
}

// Leave raises the time-to-leave alerts that are due: for a timed event
// with a place, from LeaveMinutes before its start until it starts, on a
// calendar kept here or connected and read lately (leaveFresh). Each is
// raised once for an event and its start, urgent, and goes when the event
// starts. Dismissed, it stays down for that start; only a new start alerts
// again. While it is up it follows the event: it is taken down when the
// event is removed, hidden, or no longer read, or the alert is turned off,
// and raised again if the event is due again before it starts; and it says
// what the event now says when that changes.
//
// The notice goes to exactly who may see the event, or fewer: everyone when
// the wall with nobody signed in may see it; else the people its calendar is
// given to and the parents, when it is given to named people; else the
// parents. A change of readers takes the old notice down and raises the new. A calendar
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
	gone, changed, err := s.settleLeaves(ctx, local.Now, due)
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
	if raised+changed+gone == 0 {
		return nil
	}
	return kit.Record(ctx, s.deps, kit.Entry{
		Module: ID, Kind: "leave", Title: "Said it is time to leave", Started: local.Now,
		Facts: []kit.Fact{kit.Count("raised", raised), kit.Count("changed", changed), kit.Count("taken down", gone)},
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
	feeds, err := listFeeds(ctx, s.deps.DB)
	if err != nil {
		return nil, err
	}
	fresh := make(map[int64]bool, len(feeds))
	for i := range feeds {
		f := &feeds[i]
		fresh[f.ID] = feedFresh(f, local.Now)
	}
	active, err := s.active(ctx)
	if err != nil {
		return nil, err
	}
	placed := map[int64]bool{}
	var forWall, forParents, copies []home.Event
	for i := range kept {
		e := &kept[i]
		if e.AllDay || !e.StartsAt.After(local.Now) || e.StartsAt.After(last) || !fresh[e.FeedID] {
			continue
		}
		placed[e.ID] = e.Shows == showsEverything && oneLine(e.Location, leavePlaceMost) != ""
		one := shown(e, local, active)
		forParents = append(forParents, one)
		copies = append(copies, one)
		if wall.Can(true, feedThing(e.FeedID), feedsThing) {
			forWall = append(forWall, one)
		}
	}
	forWall, forParents = mergeSame(forWall), mergeSame(forParents)
	everyone := make(map[sameKey]bool, len(forWall))
	var out []leaveAlert
	for i := range forWall {
		everyone[keyOf(&forWall[i])] = true
		if a, ok := leaveOf(&forWall[i], placed); ok {
			out = append(out, a)
		}
	}
	for i := range forParents {
		if everyone[keyOf(&forParents[i])] {
			continue
		}
		more, err := s.narrowerLeaves(ctx, &forParents[i], copies, placed)
		if err != nil {
			return nil, err
		}
		out = append(out, more...)
	}
	return out, nil
}

// readers is a group of named people who may read the same copies of an event.
type readers struct {
	people []int64
	copies []home.Event
}

// narrowerLeaves is the alerts for an event the wall may not see. An alert a
// person gets is built from exactly the copies that person may read, merged
// as their own read merges them (filter, then mergeSame): the words, the
// place and the test that there is a place come from those copies and no
// others. The people the event's calendars are given to are grouped by the
// set of copies each may read, and each group has one notice (one calendar,
// the common case, is one notice). The parents' notice is built from every
// copy, and is raised unless one group already reads exactly those words
// from every copy: in the mixed case, where some copy is read by nobody
// named or the words differ, a parent is told twice for one event.
func (s *Service) narrowerLeaves(ctx context.Context, merged *home.Event, copies []home.Event, placed map[int64]bool) ([]leaveAlert, error) {
	full, hasFull := leaveOf(merged, placed)
	seen, err := s.seenBy(ctx, merged.Sources)
	if err != nil {
		return nil, err
	}
	if seen.Audience != store.AudiencePeople {
		if !hasFull {
			return nil, nil
		}
		full.parents = true
		return []leaveAlert{full}, nil
	}
	mine := make([]home.Event, 0, len(merged.Sources))
	for i := range copies {
		if slices.ContainsFunc(merged.Sources, func(f home.EventFeed) bool { return f.EntryID == copies[i].EntryID }) {
			mine = append(mine, copies[i])
		}
	}
	var groups []*readers
	byCopies := map[string]*readers{}
	for _, person := range seen.PersonIDs {
		sight, err := kit.SeesAs(ctx, s.deps.DB, auth.Principal{Kind: auth.KindPIN, Role: auth.RoleKid, PersonID: person})
		if err != nil {
			return nil, err
		}
		var readable []home.Event
		var key strings.Builder
		for i := range mine {
			if sight.Can(true, feedThing(mine[i].Sources[0].FeedID), feedsThing) {
				readable = append(readable, mine[i])
				key.WriteString(strconv.FormatInt(mine[i].EntryID, 10) + ",")
			}
		}
		if len(readable) == 0 {
			continue
		}
		g, ok := byCopies[key.String()]
		if !ok {
			g = &readers{copies: readable}
			byCopies[key.String()] = g
			groups = append(groups, g)
		}
		g.people = append(g.people, person)
	}
	var out []leaveAlert
	same := false
	read := map[int64]bool{}
	for _, g := range groups {
		slices.Sort(g.people)
		for i := range g.copies {
			read[g.copies[i].EntryID] = true
		}
		merged := mergeSame(slices.Clone(g.copies))
		for i := range merged {
			a, ok := leaveOf(&merged[i], placed)
			if !ok {
				continue
			}
			a.people = g.people
			// One notice for each set of people, so each is its own subject.
			a.subject += peopleTail(g.people)
			// The notice is about a person only when that person reads it.
			if a.personID != nil && !slices.Contains(a.people, *a.personID) {
				a.personID = nil
			}
			same = same || hasFull && a.title == full.title && a.detail == full.detail
			out = append(out, a)
		}
	}
	if hasFull && (!same || len(read) != len(mine)) {
		full.parents = true
		out = append(out, full)
	}
	return out, nil
}

// peopleTail is the digits that follow a start in the subject of an alert
// for named people: each id as eight digits, in order, so one set is one
// subject and no two sets share one. The table holds only digits in a
// subject, and a start alone is ten, so a tail never makes another alert's
// subject.
func peopleTail(ids []int64) string {
	var b strings.Builder
	for _, id := range ids {
		fmt.Fprintf(&b, "%08d", id)
	}
	return b.String()
}

// leaveOf is the alert for an event as one audience sees it, and whether it
// has one: not when it shows only its times, when none of its copies has a
// place, or when everyone it involves has left the family.
// shown has already left out anyone who is not active, so an event that is
// nobody's and not the family's is one whose people have all left.
func leaveOf(e *home.Event, placed map[int64]bool) (leaveAlert, bool) {
	if e.Masked || !slices.ContainsFunc(e.Sources, func(f home.EventFeed) bool { return placed[f.EntryID] }) {
		return leaveAlert{}, false
	}
	if len(e.PersonIDs) == 0 && !e.Family {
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
	if len(e.PersonIDs) == 1 {
		a.personID = &e.PersonIDs[0]
	}
	return a, true
}

// raiseLeave raises an alert that was never raised for its event and
// start, and says whether this call raised it. The row is claimed first, so
// two runs at once raise it once; a raise that fails gives the claim back,
// for the next run.
func (s *Service) raiseLeave(ctx context.Context, now time.Time, a *leaveAlert) (bool, error) {
	won, err := claimLeave(ctx, s.deps.DB, a.subject, a.said(), a.start, now)
	if err != nil || !won {
		return false, err
	}
	if err := s.putUp(ctx, a); err != nil {
		if back := deleteLeave(ctx, s.deps.DB, a.subject); back != nil {
			return false, fmt.Errorf("%w (and the claim stays: %w)", err, back)
		}
		return false, err
	}
	return true, nil
}

// putUp puts an alert's notice up, or changes the one that is up for the
// same audience.
func (s *Service) putUp(ctx context.Context, a *leaveAlert) error {
	p := store.NoticeParams{
		Type: LeaveNotice, Subject: a.subject, Level: "urgent", PersonID: a.personID,
		Title: a.title, Detail: a.detail, ExpiresAt: &a.start,
	}
	var opts []kit.RaiseOption
	switch {
	case a.parents:
		opts = append(opts, kit.ForParents())
	case len(a.people) > 0:
		opts = append(opts, kit.For(a.people...))
	}
	_, err := kit.Raise(ctx, s.deps, p, opts...)
	return err
}

// settleLeaves brings every alert already raised for an event that has not
// started into line with what is due now, and says how many it took down
// and how many it changed. One that is up and no longer due (the event
// removed, moved, hidden or no longer read, or the alert turned off) is
// taken down and its row forgotten, so it is raised again if the event is
// due again before it starts. One that is still up but should say
// something else, or say it to other people, says it now. One a person
// dismissed stays down for that start, and its row stays. Rows are
// forgotten a day after their start.
//
// The rows hold the event's id in their subject and not as a foreign key:
// a row must outlive its event, because the run after an event is removed
// is what takes its notice down.
func (s *Service) settleLeaves(ctx context.Context, now time.Time, due []leaveAlert) (gone, changed int, err error) {
	if err := forgetLeaves(ctx, s.deps.DB, now.Add(-24*time.Hour)); err != nil {
		return 0, 0, err
	}
	live, err := listLiveLeaves(ctx, s.deps.DB, now)
	if err != nil {
		return 0, 0, err
	}
	notices, err := s.deps.DB.NoticeList(ctx, store.ParentReader)
	if err != nil {
		return 0, 0, err
	}
	up := map[string]store.Notice{}
	for i := range notices {
		if notices[i].Type == LeaveNotice {
			up[notices[i].Subject] = notices[i]
		}
	}
	for _, row := range live {
		n, isUp := up[row.Subject]
		i := slices.IndexFunc(due, func(a leaveAlert) bool { return a.subject == row.Subject })
		if i < 0 {
			// Up means nobody dismissed it: this is the system taking it
			// down, so the row goes too, and it is raised again if the event
			// is due again before it starts. One a person dismissed is not
			// up, and its row stays.
			if isUp {
				if err := kit.Clear(ctx, s.deps, LeaveNotice, row.Subject); err != nil {
					return gone, changed, err
				}
				if err := deleteLeave(ctx, s.deps.DB, row.Subject); err != nil {
					return gone, changed, err
				}
				gone++
			}
			continue
		}
		a := &due[i]
		said := a.said()
		if said == row.SaidHash {
			continue
		}
		// Only the run that records the new words says them, so two runs at
		// once change it once.
		won, err := resayLeave(ctx, s.deps.DB, row.Subject, row.SaidHash, said)
		if err != nil {
			return gone, changed, err
		}
		if !won || !isUp {
			continue
		}
		// What is recorded says what is up. When putting the new words up
		// fails the old words go back, so the next run says it again. When
		// the old notice was already taken down, nothing is up and nobody
		// dismissed it: the row goes too, so the next run raises it fresh
		// and never reads the gap as a dismissal.
		if cleared, err := s.sayAgain(ctx, a, &n); err != nil {
			var undo error
			if cleared {
				undo = deleteLeave(ctx, s.deps.DB, row.Subject)
			} else {
				_, undo = resayLeave(ctx, s.deps.DB, row.Subject, said, row.SaidHash)
			}
			if undo != nil {
				return gone, changed, fmt.Errorf("%w (and the alert's record stays: %w)", err, undo)
			}
			return gone, changed, err
		}
		changed++
	}
	return gone, changed, nil
}

// sayAgain puts an alert that is up as it now is: another audience or other
// people take the old notice down first. It says whether it did, so a failed
// raise after that is told apart from one that left the old notice up.
func (s *Service) sayAgain(ctx context.Context, a *leaveAlert, up *store.Notice) (cleared bool, err error) {
	if !a.isFor(up) {
		if err := kit.Clear(ctx, s.deps, LeaveNotice, a.subject); err != nil {
			return false, err
		}
		cleared = true
	}
	return cleared, s.putUp(ctx, a)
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

// feedFresh says whether a calendar's events are current enough to send the
// family out on (leaveFresh).
func feedFresh(f *feed, now time.Time) bool {
	if f.AccountID == nil {
		return f.PulledAt == nil
	}
	return f.PulledAt != nil && now.Sub(*f.PulledAt) <= leaveFresh
}

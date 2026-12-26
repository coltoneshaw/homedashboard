package movies

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// What the mirror of Seerr's requests reads, and how much of it. Like the
// shelf's, every number is a promise to Seerr not to read more.
const (
	// mirrorEvery is how often the Sync runs: Seerr's requests are read each
	// time, which is a single call when the household asks for few films.
	mirrorEvery = 5 * time.Minute
	// availableEvery is how often the list of films at home is read.
	availableEvery = time.Hour
	// pageSize is how many rows one call asks for.
	pageSize = 100
	// requestPages and availablePages bound a run: at most 1,000 requests and
	// 1,000 films at home are read, so at most 10 calls to each. A household
	// with more leaves the oldest requests (Seerr sends the latest changed
	// first) and the last films out.
	requestPages   = 10
	availablePages = 10
	// unknownPerRun is the most films with no row yet that one run reads in
	// full. The library films still unread are kept between runs
	// (movie_seerr_unread), so every five minute run reads the next 40 and a
	// library fills at 40 films a run, 480 an hour: 400 films take about 10
	// runs, under an hour. Films already kept are read again on detailEvery.
	unknownPerRun = 40
	// parkAfter is how many failed full reads park a film: it is not read
	// again for parkedRetry, and then once a day, so a film Seerr fixes later
	// still arrives (its next daily read succeeds, the film is kept and its
	// row here goes). A parked film never takes a slot from one not yet
	// tried. A failed read counts when Seerr answered the lists and the reads
	// that worked outnumber the ones that failed, or when none worked.
	parkAfter   = 3
	parkedRetry = 24 * time.Hour
)

// Seerr's request statuses, and the media statuses the mirror cares about.
const (
	requestPendingApproval = 1
	requestApproved        = 2
	requestDeclined        = 3
	requestFailed          = 4
	requestCompleted       = 5

	mediaBlocklisted = 6
	mediaDeleted     = 7
)

// What a film is, in Seerr's words, and to the family. The seerr status
// words are Seerr's own, for the film's request.
const (
	stateHome     = "home"
	stateWaiting  = "waiting"
	stateComing   = "coming"
	stateDeclined = "declined"

	seerrAvailable = "available"
	seerrPending   = "pendingApproval"
	seerrApproved  = "approved"
	seerrDeclined  = "declined"
	seerrFailed    = "failed"

	// noticeFailed is raised, for parents, for a request Seerr could not
	// get.
	noticeFailed = ID + ".failed"
)

// mirrored is one film as Seerr's requests and library say it is.
type mirrored struct {
	ID    int64
	State string
	Seerr string
	Name  *string
	Title string
	// SeerrUser is Seerr's id for who filed the request; 0 when none.
	SeerrUser int64
	// RequestID is Seerr's id for the request the state comes from; 0 for a
	// film at home that no request says.
	RequestID int64
}

// rank puts a film that several requests speak of in one state: at home
// beats on its way beats waiting beats declined.
func rank(state string) int {
	return slices.Index([]string{stateHome, stateComing, stateWaiting, stateDeclined}, state)
}

// libraryLast is 1 for the films at home, which wait their turn.
func libraryLast(state string) int {
	if state == stateHome {
		return 1
	}
	return 0
}

type seerrRequest struct {
	ID     int64 `json:"id"`
	Status int   `json:"status"`
	Media  struct {
		TmdbID int64 `json:"tmdbId"`
		Status int   `json:"status"`
	} `json:"media"`
	RequestedBy struct {
		ID          int64  `json:"id"`
		Username    string `json:"username"`
		DisplayName string `json:"displayName"`
	} `json:"requestedBy"`
}

type seerrRequests struct {
	PageInfo struct {
		Pages   int `json:"pages"`
		Results int `json:"results"`
	} `json:"pageInfo"`
	Results []seerrRequest `json:"results"`
}

type seerrMedia struct {
	TmdbID    int64  `json:"tmdbId"`
	MediaType string `json:"mediaType"`
	Status    int    `json:"status"`
}

type seerrMediaList struct {
	PageInfo struct {
		Pages   int `json:"pages"`
		Results int `json:"results"`
	} `json:"pageInfo"`
	Results []seerrMedia `json:"results"`
}

// listed says how much of one Seerr list a run read: rows read, rows Seerr
// reported, and whether the page bound cut the list short.
type listed struct {
	Read, Total int
	Cut         bool
}

// note is the sentence for Admin when the list was cut, else nothing.
func (l listed) note(what string) string {
	if !l.Cut {
		return ""
	}
	return fmt.Sprintf(" Read %d of %d %s; the rest is cut.", l.Read, l.Total, what)
}

// stateOfRequest says what one request makes of its film, and whether it
// says anything: a status nobody knows is left out.
func stateOfRequest(r seerrRequest) (state, status string, ok bool) {
	switch {
	case r.Media.Status == statusAvailable:
		return stateHome, seerrAvailable, true
	case r.Status == requestCompleted:
		if r.Media.Status == mediaDeleted || r.Media.Status == mediaBlocklisted {
			return "", "", false
		}
		return stateHome, seerrAvailable, true
	case r.Status == requestPendingApproval:
		return stateWaiting, seerrPending, true
	case r.Status == requestApproved:
		return stateComing, seerrApproved, true
	case r.Status == requestFailed:
		return stateComing, seerrFailed, true
	case r.Status == requestDeclined:
		return stateDeclined, seerrDeclined, true
	}
	return "", "", false
}

// readRequests reads Seerr's movie requests, latest changed first, up to
// requestPages pages. A film asked for twice is one entry, the one furthest
// along.
func (s *Service) readRequests(ctx context.Context, conn *outside.Conn, root string) ([]mirrored, listed, error) {
	var out []mirrored
	at := map[int64]int{}
	var got listed
	for page := 0; page < requestPages; page++ {
		q := url.Values{
			"take": {strconv.Itoa(pageSize)}, "skip": {strconv.Itoa(page * pageSize)},
			"filter": {"all"}, "mediaType": {"movie"}, "sort": {"modified"},
		}
		var p seerrRequests
		if err := conn.JSON(ctx, call(conn, root, "/request?"+q.Encode()), &p); err != nil {
			return nil, listed{}, fmt.Errorf("movies: read seerr's requests: %w", refused(err))
		}
		got.Read += len(p.Results)
		got.Total = max(p.PageInfo.Results, got.Read)
		for _, r := range p.Results {
			id := r.Media.TmdbID
			state, status, ok := stateOfRequest(r)
			if !ok || id <= 0 || id > 2147483647 {
				continue
			}
			m := mirrored{ID: id, State: state, Seerr: status, Name: askedBy(r), RequestID: max(r.ID, 0), SeerrUser: max(r.RequestedBy.ID, 0)}
			if i, seen := at[id]; seen {
				if rank(state) < rank(out[i].State) {
					out[i] = m
				}
				continue
			}
			at[id] = len(out)
			out = append(out, m)
		}
		if page+1 >= p.PageInfo.Pages {
			break
		}
		got.Cut = page+1 == requestPages
	}
	return out, got, nil
}

// askedBy is the name Seerr has for who asked: the display name, else the
// user name, as plain text and never an email address. Nil when there is
// none, or one Postgres would refuse or that looks like an address.
func askedBy(r seerrRequest) *string {
	for _, n := range []string{r.RequestedBy.DisplayName, r.RequestedBy.Username} {
		n = plainText(n, 100)
		if n != "" && textOK(n) && !strings.Contains(n, "@") {
			return &n
		}
	}
	return nil
}

// readAvailable reads the ids of the films Seerr has at home, up to
// availablePages pages.
func (s *Service) readAvailable(ctx context.Context, conn *outside.Conn, root string) ([]int64, listed, error) {
	var ids []int64
	var got listed
	for page := 0; page < availablePages; page++ {
		q := url.Values{"take": {strconv.Itoa(pageSize)}, "skip": {strconv.Itoa(page * pageSize)}, "filter": {"available"}}
		var p seerrMediaList
		if err := conn.JSON(ctx, call(conn, root, "/media?"+q.Encode()), &p); err != nil {
			return nil, listed{}, fmt.Errorf("movies: read seerr's films at home: %w", refused(err))
		}
		got.Read += len(p.Results)
		got.Total = max(p.PageInfo.Results, got.Read)
		for _, m := range p.Results {
			if m.MediaType == "movie" && m.Status == statusAvailable && m.TmdbID > 0 && m.TmdbID <= 2147483647 {
				ids = append(ids, m.TmdbID)
			}
		}
		if page+1 >= p.PageInfo.Pages {
			break
		}
		got.Cut = page+1 == availablePages
	}
	return ids, got, nil
}

// pullMirror is the part of the Sync that keeps which films are at home, on
// their way, waiting for a yes and declined. It reads Seerr first, then reads
// in full the films it has no row for, and only then swaps the sets in one
// transaction: a run that fails anywhere leaves the last sets as they were.
func (s *Service) pullMirror(ctx context.Context, conn *outside.Conn, root string, now time.Time) (home.SyncReport, error) {
	// Before the first read: an answer made after this is newer than what the
	// swap below holds.
	began, err := answersSoFar(ctx, s.deps.DB)
	if err != nil {
		return home.SyncReport{}, err
	}
	reqs, asked, err := s.readRequests(ctx, conn, root)
	if err != nil {
		return home.SyncReport{}, err
	}
	at, err := shelfTime(ctx, s.deps.DB, stateHome)
	if err != nil {
		return home.SyncReport{}, fmt.Errorf("movies: read when films at home were read: %w", err)
	}
	seeded, err := seededOn(ctx, s.deps.DB, stateHome)
	if err != nil {
		return home.SyncReport{}, fmt.Errorf("movies: check for seeded films: %w", err)
	}
	homeDue := at == nil || seeded || now.Sub(*at) >= availableEvery-time.Minute

	byID := map[int64]mirrored{}
	var order []int64
	add := func(m mirrored) {
		if old, ok := byID[m.ID]; ok {
			if rank(m.State) >= rank(old.State) {
				return
			}
		} else {
			order = append(order, m.ID)
		}
		byID[m.ID] = m
	}
	for _, m := range reqs {
		add(m)
	}
	// What the last runs found they could not read, kept across the hourly
	// rebuild for the films still in the library.
	oldUnread, err := unreadFilms(ctx, s.deps.DB)
	if err != nil {
		return home.SyncReport{}, fmt.Errorf("movies: read the films still to read: %w", err)
	}
	tries := make(map[int64]unreadFilm, len(oldUnread))
	for _, u := range oldUnread {
		tries[u.ID] = u
	}
	var homeIDs []int64
	var library listed
	if homeDue {
		if homeIDs, library, err = s.readAvailable(ctx, conn, root); err != nil {
			return home.SyncReport{}, err
		}
	} else {
		// Between hourly reads: the films kept, then the ones the last run
		// had no room to read.
		if homeIDs, err = mirrorIDs(ctx, s.deps.DB, stateHome); err != nil {
			return home.SyncReport{}, fmt.Errorf("movies: read the films at home: %w", err)
		}
		for _, u := range oldUnread {
			if !u.Kept {
				homeIDs = append(homeIDs, u.ID)
			}
		}
	}
	for _, id := range homeIDs {
		add(mirrored{ID: id, State: stateHome, Seerr: seerrAvailable})
	}

	// Waiting and on their way first: the films a family is waiting on come
	// before the library when a run can only read so many.
	slices.SortStableFunc(order, func(a, b int64) int {
		return cmp.Compare(libraryLast(byID[a].State), libraryLast(byID[b].State))
	})
	kept, err := getFilms(ctx, s.deps.DB, order)
	if err != nil {
		return home.SyncReport{}, fmt.Errorf("movies: read kept films: %w", err)
	}
	have := map[int64]bool{}
	for i := range kept {
		have[kept[i].ID] = true
	}
	type reading struct {
		id    int64
		since time.Time
	}
	var reads []reading
	queued := map[int64]bool{}
	queue := func(id int64, since time.Time) {
		if !queued[id] {
			queued[id] = true
			reads = append(reads, reading{id, since})
		}
	}
	// Untried films first, then the ones that failed before, then the
	// parked ones, each once a day.
	unknown := 0
	for _, class := range []int{0, 1, 2} {
		for _, id := range order {
			if have[id] || unknown >= unknownPerRun || queued[id] {
				continue
			}
			t := tries[id]
			c := 0
			switch {
			case t.Attempts >= parkAfter:
				c = 2
				if t.TriedAt != nil && now.Sub(*t.TriedAt) < parkedRetry {
					continue
				}
			case t.Attempts > 0 || t.TriedAt != nil:
				// Failed before, counted or not: it waits behind the untried.
				c = 1
			}
			if c == class {
				unknown++
				queue(id, now.Add(-detailEvery))
			}
		}
	}
	// A film a seed wrote is read again whatever its age: it is not Seerr's.
	for i := range kept {
		if kept[i].IsSample {
			queue(kept[i].ID, now)
		}
	}
	// A kept film whose refresh keeps failing is parked the same way, and
	// left out here so it takes no slot from the others.
	var parkedKept []int64
	for _, u := range oldUnread {
		if u.Kept && u.Attempts >= parkAfter && u.TriedAt != nil && now.Sub(*u.TriedAt) < parkedRetry {
			parkedKept = append(parkedKept, u.ID)
		}
	}
	stale, err := staleDetailIDs(ctx, s.deps.DB, order, now.Add(-detailEvery), detailsPerRun, parkedKept)
	if err != nil {
		return home.SyncReport{}, fmt.Errorf("movies: pick films to read: %w", err)
	}
	read, tried := 0, 0
	failedRead, readOK := map[int64]bool{}, map[int64]bool{}
	answered := 0
	var lastErr error
	for _, id := range stale {
		queue(id, now.Add(-detailEvery))
	}
	for _, r := range reads {
		id := r.id
		tried++
		if err := s.readOnce(ctx, id, r.since); err != nil {
			failedRead[id] = true
			if errors.Is(err, errNotAFilm) || outside.StatusOf(err) == http.StatusNotFound {
				// Seerr is up and says no: not a reason to keep the last sets.
				answered++
				continue
			}
			lastErr = err
			continue
		}
		readOK[id] = true
		read++
	}
	// Seerr answered the lists above, or the run would have ended there, so a
	// run whose film reads all failed is never an outage. The failures count
	// against their films only when the reads that worked (a plain no
	// included) outnumber the reads that failed with no answer: five or six
	// bad films among forty still count, thirty reads of which twenty fail do
	// not. When none worked, the lists cannot say whether these few films are
	// bad or Seerr's film details fail for every film (its own upstream is
	// down), and counting the second would park good films. A few kept films
	// tell: when one reads, details work and the failures count. When none
	// does, or there is none to try, nobody is counted this run.
	countsAgainst := read+answered > len(failedRead)-answered
	if read == 0 && answered == 0 && tried > 0 {
		countsAgainst = detailsWork(ctx, kept, failedRead, func(ctx context.Context, id int64) error {
			_, err := s.fetchFilm(ctx, id)
			return err
		})
	}

	rows, err := getFilms(ctx, s.deps.DB, order)
	if err != nil {
		return home.SyncReport{}, fmt.Errorf("movies: read kept films: %w", err)
	}
	var sets []mirrored
	have = map[int64]bool{}
	for i := range rows {
		have[rows[i].ID] = true
	}
	// The films Seerr has not given in full, for the next run: library films
	// with no row yet, and kept ones whose refresh failed.
	var unread []unreadFilm
	parked, failing, fresh, toRead := 0, 0, 0, 0
	for _, id := range order {
		u, had := tries[id]
		u.ID, u.Kept = id, have[id]
		switch {
		case u.Kept && (readOK[id] || (!had && !failedRead[id])):
			continue
		case !u.Kept && byID[id].State != stateHome:
			continue
		}
		if failedRead[id] {
			// Always when it was tried, so a film that failed in a partial outage
			// goes behind the untried ones next run; counted only in a run that
			// is not one.
			if countsAgainst {
				u.Attempts++
			}
			u.TriedAt = &now
			if countsAgainst && u.Attempts == 1 {
				fresh++
			}
		}
		if u.Attempts > 0 {
			failing++
		}
		if u.Attempts >= parkAfter {
			parked++
		}
		if !u.Kept {
			toRead++
		}
		unread = append(unread, u)
	}
	// Counts only, and no address: a warning only when a film starts failing,
	// the same films failing again or sitting parked are not news.
	if len(failedRead) > 0 {
		log := kit.Log(ctx, s.deps.Log)
		msg := fmt.Sprintf("movies: Seerr could not give %d films", failing)
		if fresh > 0 || !countsAgainst {
			log.Warn(msg, "new", fresh, "parked", parked, "cause", why(lastErr))
		} else {
			log.Info(msg, "new", fresh, "parked", parked, "cause", why(lastErr))
		}
	}
	for i := range rows {
		m := byID[rows[i].ID]
		m.Title = rows[i].Title
		sets = append(sets, m)
	}
	// The ones at home read by name, the others as Seerr listed them.
	slices.SortStableFunc(sets, func(a, b mirrored) int {
		if a.State == stateHome && b.State == stateHome {
			return cmp.Or(cmp.Compare(strings.ToLower(a.Title), strings.ToLower(b.Title)), cmp.Compare(a.ID, b.ID))
		}
		return 0
	})
	failedBefore, err := failedIDs(ctx, s.deps.DB)
	if err != nil {
		return home.SyncReport{}, fmt.Errorf("movies: read failed requests: %w", err)
	}
	waitingBefore, err := waitingIDs(ctx, s.deps.DB)
	if err != nil {
		return home.SyncReport{}, fmt.Errorf("movies: read waiting requests: %w", err)
	}
	waitingNow := map[int64]bool{}
	for _, m := range sets {
		if m.State == stateWaiting {
			waitingNow[m.ID] = true
		}
	}
	for _, id := range waitingBefore {
		if !waitingNow[id] {
			if err := kit.Clear(ctx, s.deps, noticeWaiting, strconv.FormatInt(id, 10)); err != nil {
				return home.SyncReport{}, fmt.Errorf("movies: clear a waiting notice: %w", err)
			}
		}
	}
	failedNow := map[int64]string{}
	for _, m := range sets {
		if m.Seerr == seerrFailed {
			failedNow[m.ID] = m.Title
		}
	}
	// Taken down before the swap: a run that fails after it raises them
	// again, and one that fails before it leaves them standing.
	for _, id := range failedBefore {
		if _, still := failedNow[id]; !still {
			if err := kit.Clear(ctx, s.deps, noticeFailed, strconv.FormatInt(id, 10)); err != nil {
				return home.SyncReport{}, fmt.Errorf("movies: clear a failed request: %w", err)
			}
		}
	}
	changed, err := swapMirror(ctx, s.deps.DB, sets, unread, homeDue, now, began)
	if err != nil {
		return home.SyncReport{}, fmt.Errorf("movies: keep the mirror: %w", err)
	}
	for id, title := range failedNow {
		_, err := kit.Raise(ctx, s.deps, store.NoticeParams{
			Type: noticeFailed, Subject: strconv.FormatInt(id, 10),
			Title:  "Seerr could not get " + title,
			Detail: "The download for this request failed. Open Seerr to look at it.",
		}, kit.ForParents())
		if err != nil {
			return home.SyncReport{}, fmt.Errorf("movies: raise a failed request: %w", err)
		}
	}
	counts := map[string]int{}
	for _, m := range sets {
		counts[m.State]++
	}
	summary := fmt.Sprintf("%d at home, %d on their way, %d waiting, %d declined.",
		counts[stateHome], counts[stateComing], counts[stateWaiting], counts[stateDeclined])
	if toRead > 0 {
		summary += fmt.Sprintf(" %d films at home still to read.", toRead)
	}
	if parked > 0 {
		summary += fmt.Sprintf(" Seerr could not give %d films; parked after %d tries and tried again once a day.", parked, parkAfter)
	}
	for _, c := range []struct {
		l    listed
		what string
	}{{asked, "requests"}, {library, "films at home"}} {
		if note := c.l.note(c.what); note != "" {
			summary += note
			kit.Log(ctx, s.deps.Log).Warn("movies: seerr has more than one run reads", "list", c.what, "read", c.l.Read, "total", c.l.Total)
		}
	}
	report := home.SyncReport{Fetched: asked.Read + library.Read, Summary: summary}
	if changed {
		report.Changed = len(sets)
	}
	return report, nil
}

// stated tells each film what it is to the family. Once Seerr's requests
// have been read, a film in none of the sets is available to ask for, even if
// an older read of the film said otherwise; before that, a film is what its
// media status says.
func (s *Service) stated(ctx context.Context, films []Film) ([]Film, error) {
	if len(films) == 0 {
		return films, nil
	}
	ids := make([]int64, len(films))
	for i := range films {
		ids[i] = films[i].ID
	}
	rows, read, err := mirrorStates(ctx, s.deps.DB, ids)
	if err != nil {
		return nil, fmt.Errorf("movies: read what seerr says of the films: %w", err)
	}
	reader := auth.From(ctx)
	parent := reader.Parent()
	offered := kit.OffersParent(reader)
	picked, err := s.fridayPick(ctx)
	if err != nil {
		return nil, err
	}
	sight, err := kit.Sees(ctx, s.deps.DB)
	if err != nil {
		return nil, fmt.Errorf("movies: read what the reader sees: %w", err)
	}
	for i := range films {
		switch row, ok := rows[films[i].ID]; {
		case ok:
			films[i].State, films[i].AskedByName, films[i].AskedBy = row.State, row.Name, row.AskedBy
			// The detail of a failed request is for parents: anyone else is
			// told it was approved, which it was, and the state stays.
			switch {
			case row.Status == seerrAvailable:
			case row.Status == seerrFailed && !parent:
				films[i].SeerrStatus = seerrApproved
			default:
				films[i].SeerrStatus = row.Status
			}
		case read:
			films[i].State = "available"
		}
		films[i].CanAnswer = offered && films[i].State == stateWaiting
		films[i].CanRetry = parent && films[i].SeerrStatus == seerrFailed
		films[i].IsFriday = picked == films[i].ID && films[i].State == stateHome && may(sight, films[i].Age)
	}
	return films, nil
}

// detailsProbes is how many kept films a run whose every film read fails
// tries again, to tell bad films from film details failing for all.
const detailsProbes = 3

// detailsDeadline bounds the whole probe step, all three reads together. The
// Sync runs every 5 minutes (mirrorEvery) and the kit's client cuts one call
// off at 10 seconds, so three slow probes could take 30 seconds on top of the
// list reads. 15 seconds is one and a half calls: a slow Seerr cannot hold a
// run near its period, and a probe it cuts off counts as did not read.
const detailsDeadline = 15 * time.Second

// detailsWork reads up to detailsProbes of the kept films that did not fail
// this run, and says whether any of them read: Seerr gives film details, so a
// film that failed is one it cannot give. False when none read, none was
// there to try, or the deadline ran out first. The reads share one context
// derived from the caller's.
func detailsWork(ctx context.Context, kept []Film, failed map[int64]bool, read func(context.Context, int64) error) bool {
	ctx, cancel := context.WithTimeout(ctx, detailsDeadline)
	defer cancel()
	tried := 0
	for i := range kept {
		if failed[kept[i].ID] {
			continue
		}
		tried++
		if tried > detailsProbes || ctx.Err() != nil {
			break
		}
		if read(ctx, kept[i].ID) == nil {
			return true
		}
	}
	return false
}

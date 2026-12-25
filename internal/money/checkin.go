package money

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
	"github.com/coltoneshaw/homedashboard/internal/worker"
)

// The monthly check-in is a parent's walk through the month just ended, one
// step at a time, with a note a parent writes on each. It is asked for in the
// first days of the next month. Only that month, while it is not finished,
// takes notes; every earlier month is read-only.

const (
	eventCheckin = topic + ".checkin"

	// noticeCheckin is raised, for parents, in the first days of a month
	// until the month before it is finished. Its subject is that month, so a
	// notice a parent dismissed stays dismissed.
	noticeCheckin = ID + ".checkin"

	// checkinDays is how many days into a month the check-in is asked for.
	checkinDays = 7
)

// checkinSteps are the steps of a check-in, in order.
var checkinSteps = []string{"goals", "budget", "savings", "waiting"}

// Jobs keeps the check-in notice matching the calendar.
func (s *Service) Jobs() []worker.Job {
	return []worker.Job{{Name: ID + ".checkin", Every: time.Hour, Run: s.NoteCheckin}}
}

// NoteCheckin makes the parents' check-in notice match today: up in the first
// days of a month while the month before is not finished, down otherwise.
func (s *Service) NoteCheckin(ctx context.Context) error {
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return fmt.Errorf("money: check-in notice: %w", err)
	}
	month := checkinMonth(local.Today)
	done, err := s.checkinDone(ctx, month)
	if err != nil {
		return fmt.Errorf("money: check-in notice: %w", err)
	}
	if local.Today.Day > checkinDays || done {
		return s.clearCheckinNotice(ctx, month)
	}
	title := "Month check-in"
	detail := local.Today.MonthStart().AddMonths(-1).Month.String() + "'s check-in is ready."
	if _, err := kit.Raise(ctx, s.deps, store.NoticeParams{Type: noticeCheckin, Subject: month, Title: title, Detail: detail}, kit.ForParents()); err != nil {
		return fmt.Errorf("money: raise the check-in notice: %w", err)
	}
	return nil
}

func (s *Service) clearCheckinNotice(ctx context.Context, month string) error {
	if err := kit.Clear(ctx, s.deps, noticeCheckin, month); err != nil {
		return fmt.Errorf("money: clear the check-in notice: %w", err)
	}
	return nil
}

// checkinMonth is the month a check-in held today looks back on, "YYYY-MM".
func checkinMonth(today dates.Date) string {
	return today.MonthStart().AddMonths(-1).String()[:7]
}

func (s *Service) checkinDone(ctx context.Context, month string) (bool, error) {
	c, ok, err := findCheckin(ctx, s.deps.DB, month)
	return ok && c.Finished, err
}

// checkinRoutes are the endpoints a parent walks the check-in with.
func (s *Service) checkinRoutes(api huma.API) {
	huma.Register(api, kit.Op("get-money-checkin", http.MethodGet, "/money/checkin",
		"A month's check-in: its notes, and last month's", "Money", auth.CapParent,
		kit.Describe("Without a month, the month just ended. A finished month or one before that is read-only: "+
			"it can be read and not written. Notes are free text a parent wrote.")),
		s.getCheckin)
	huma.Register(api, kit.Op("set-money-checkin-note", http.MethodPut, "/money/checkin/{month}/notes/{step}",
		"Write the note on one step of a month's check-in", "Money", auth.CapParent,
		kit.Describe("Only the month just ended, while it is not finished, takes a note. An empty body takes the note away."),
		kit.Tells(eventCheckin, topic)), s.setCheckinNote)
	huma.Register(api, kit.Op("finish-money-checkin", http.MethodPost, "/money/checkin/{month}/finish",
		"Finish a month's check-in", "Money", auth.CapParent,
		kit.Describe("Only the month just ended. Finishing takes the check-in notice down. A finished check-in is read-only."),
		kit.Tells(eventCheckin, topic)), s.finishCheckin)
}

type checkinOutput struct{ Body wire.MoneyCheckin }

type checkinQuery struct {
	Month string `query:"month" pattern:"^[0-9]{4}-(0[1-9]|1[0-2])$" doc:"The month looked back on, YYYY-MM. Default: the month just ended."`
}

type checkinNoteInput struct {
	Month string `path:"month" pattern:"^[0-9]{4}-(0[1-9]|1[0-2])$" doc:"The month looked back on, YYYY-MM."`
	Step  string `path:"step" enum:"goals,budget,savings,waiting" doc:"The step."`
	Body  wire.MoneyCheckinNoteInput
}

type checkinMonthInput struct {
	Month string `path:"month" pattern:"^[0-9]{4}-(0[1-9]|1[0-2])$" doc:"The month looked back on, YYYY-MM."`
}

func (s *Service) getCheckin(ctx context.Context, in *checkinQuery) (*checkinOutput, error) {
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("money: check-in: %w", err))
	}
	now := checkinMonth(local.Today)
	month := in.Month
	if month == "" {
		month = now
	}
	out := wire.MoneyCheckin{Month: month, Steps: slices.Clone(checkinSteps)}
	if out.Notes, err = listCheckinNotes(ctx, s.deps.DB, month); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if out.Last, err = listCheckinNotes(ctx, s.deps.DB, previousMonth(month)); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if out.Finished, err = s.checkinDone(ctx, month); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	out.ReadOnly = out.Finished || month != now
	out.Due = month == now && !out.Finished && local.Today.Day <= checkinDays
	return &checkinOutput{Body: out}, nil
}

// previousMonth is the month before a "YYYY-MM" month.
func previousMonth(month string) string {
	d, err := dates.Parse(month + "-01")
	if err != nil {
		return month
	}
	return d.AddMonths(-1).String()[:7]
}

// writable refuses a month that is past, not yet over, or finished.
func (s *Service) writable(ctx context.Context, month string) error {
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return fmt.Errorf("money: check-in: %w", err)
	}
	if month != checkinMonth(local.Today) {
		return kit.Refuse("Only last month's check-in can be written. Earlier months can be read.")
	}
	done, err := s.checkinDone(ctx, month)
	if err != nil {
		return err
	}
	if done {
		return kit.Refuse("This check-in is finished.")
	}
	return nil
}

// actorID is who is acting, for a note's author; nil when unknown.
func actorID(ctx context.Context) *int64 {
	if id, ok := kit.Actor(ctx); ok {
		return &id
	}
	return nil
}

func (s *Service) setCheckinNote(ctx context.Context, in *checkinNoteInput) (*struct{}, error) {
	if err := s.writable(ctx, in.Month); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	body := cleanNote(in.Body.Body)
	by := actorID(ctx)
	now := s.deps.Clock.Now()
	err := s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		id, err := startCheckin(ctx, tx, in.Month, by, now)
		if err != nil {
			return err
		}
		return setCheckinNote(ctx, tx, id, in.Step, body, by, now)
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &struct{}{}, nil
}

func (s *Service) finishCheckin(ctx context.Context, in *checkinMonthInput) (*struct{}, error) {
	if err := s.writable(ctx, in.Month); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	by := actorID(ctx)
	now := s.deps.Clock.Now()
	err := s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		id, err := startCheckin(ctx, tx, in.Month, by, now)
		if err != nil {
			return err
		}
		return finishCheckin(ctx, tx, id, by, now)
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if err := s.clearCheckinNotice(ctx, in.Month); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &struct{}{}, nil
}

// cleanNote is a note's text with every line cleaned by kit.PlainText (so no
// NUL, control or invisible characters) and the line breaks kept.
func cleanNote(s string) string {
	lines := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	for i, l := range lines {
		lines[i] = kit.PlainText(l)
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

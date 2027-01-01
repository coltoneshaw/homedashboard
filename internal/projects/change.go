package projects

import (
	"context"
	"fmt"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

type changeInput struct {
	ID   int64 `path:"id" minimum:"1" doc:"The project's id."`
	Body wire.ProjectChange
}

type changeOutput struct {
	Body wire.ProjectChanged
}

func (s *Service) change(ctx context.Context, in *changeInput) (*changeOutput, error) {
	p, moved, err := s.changeProject(ctx, in.ID, &in.Body)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &changeOutput{Body: wire.ProjectChanged{Project: projectFor(&p, auth.From(ctx).Parent()), RowsMoved: moved}}, nil
}

// asked is what a change asks for, read and checked before anything is
// locked: nil where it leaves a part as it was.
type asked struct {
	name      string
	day       *dates.Date
	clearDay  bool
	start     *dates.TimeOfDay
	end       *dates.TimeOfDay
	clearTime bool
}

// readChange checks a change on its own: a clear beside a value is
// refused, as the calendar refuses a clearRepeat beside a repeat.
func readChange(in *wire.ProjectChange) (asked, error) {
	var a asked
	if in.ClearDay && in.Day != nil {
		return a, kit.Invalid("Clear the day or set one, not both.")
	}
	if in.ClearTime && (in.StartTime != nil || in.EndTime != nil) {
		return a, kit.Invalid("Clear the time or set one, not both.")
	}
	if in.Name != nil {
		if a.name = kit.PlainTextMax(*in.Name, 60); a.name == "" {
			return a, kit.Invalid("A project needs a name.")
		}
	}
	var err error
	if a.day, err = dayAsked(in.Day); err != nil {
		return a, err
	}
	if a.start, a.end, err = hours(in.StartTime, in.EndTime); err != nil {
		return a, err
	}
	if in.ClearDay && a.start != nil {
		return a, kit.Invalid("Hours need a day.")
	}
	a.clearDay, a.clearTime = in.ClearDay, in.ClearTime
	return a, nil
}

// applied is the project's head as the change leaves it.
func (a *asked) applied(p *projectRow) projectHead {
	h := projectHead{name: p.name, day: p.day, startTime: p.startTime, endTime: p.endTime}
	if a.name != "" {
		h.name = a.name
	}
	switch {
	case a.clearDay:
		h.day, h.startTime, h.endTime = nil, nil, nil
	case a.day != nil:
		h.day = a.day
	}
	switch {
	case a.clearTime:
		h.startTime, h.endTime = nil, nil
	case a.start != nil:
		h.startTime, h.endTime = a.start, a.end
	}
	return h
}

// changeProject renames a project, moves its day or changes its hours in
// one transaction with its board's and list's names and its list's open
// rows. A project the reader may not see answers as one not there. Its
// dinner stays on its night: a dinner planned is real, and the project
// keeps the night it was planned for.
func (s *Service) changeProject(ctx context.Context, id int64, in *wire.ProjectChange) (projectRow, int, error) {
	a, err := readChange(in)
	if err != nil {
		return projectRow{}, 0, err
	}
	sight, err := kit.Sees(ctx, s.deps.DB)
	if err != nil {
		return projectRow{}, 0, fmt.Errorf("projects: change %d: %w", id, err)
	}
	if !sight.Can(true, projectChain(id)...) {
		return projectRow{}, 0, fmt.Errorf("projects: change %d: %w", id, store.ErrNotFound)
	}
	var out projectRow
	var moved int
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		p, err := getProjectForUpdate(ctx, tx, id)
		if err != nil {
			return err
		}
		if err := s.named(ctx, tx, &p); err != nil {
			return err
		}
		h := a.applied(&p)
		if h.day == nil && h.startTime != nil {
			return kit.Invalid("Hours need a day.")
		}
		if h.name != p.name {
			if _, err := s.boards.RenameTx(ctx, tx, p.boardKey, h.name); err != nil {
				return err
			}
			// The tasks list keeps its name when the new one is another of
			// the project's lists'.
			if p.listNamed(h.name, p.listID) == 0 {
				if _, err := s.lists.RenameTx(ctx, tx, p.listID, p.name, h.name); err != nil {
					return err
				}
			}
		}
		if p.day != nil && h.day != nil {
			for _, l := range p.lists {
				n, err := s.lists.ShiftDaysTx(ctx, tx, l.id, h.day.Sub(*p.day))
				if err != nil {
					return err
				}
				moved += n
			}
		}
		if err := updateProjectHead(ctx, tx, id, &h); err != nil {
			return err
		}
		if out, err = getProject(ctx, tx, id); err != nil {
			return err
		}
		return s.named(ctx, tx, &out)
	})
	if err != nil {
		return projectRow{}, 0, fmt.Errorf("projects: change %d: %w", id, err)
	}
	return out, moved, nil
}

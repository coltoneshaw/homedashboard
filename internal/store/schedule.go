package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
)

// While a scheduled tile is off, other tiles close up over its space or
// another tile takes its place.
const (
	WhileOffCloseUp = "closeUp"
	WhileOffReplace = "replace"
)

// DaysInWeek is how many entries Schedule.Hours holds, Monday first.
const DaysInWeek = 7

// HoursMask is every bit a day's mask may use: hour 0 is bit 0.
const HoursMask = 1<<24 - 1

// Schedule says when a tile, or a whole board, shows. The hours are the
// household's local time; the server never converts them. A nil schedule is
// always shown.
type Schedule struct {
	// Hours holds seven masks, Monday first. Bit 0 of a mask is 00:00 to 01:00.
	Hours []int `json:"hours"`
	// WhileOff is WhileOffCloseUp or WhileOffReplace. Empty on a board's
	// schedule, which has only hours.
	WhileOff string `json:"whileOff,omitempty"`
	// ReplaceWith is the id of another tile on the same board, set when
	// WhileOff is WhileOffReplace and only then.
	ReplaceWith string `json:"replaceWith,omitempty"`
}

// ErrBadSchedule wraps every refusal from ValidateSchedules; its message is
// plain enough to show.
var ErrBadSchedule = errors.New("bad schedule")

func badSchedule(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrBadSchedule, fmt.Sprintf(format, args...))
}

func (s Schedule) validHours(what string) error {
	if len(s.Hours) != DaysInWeek {
		return badSchedule("the schedule of %s needs 7 days of hours, Monday first, and has %d", what, len(s.Hours))
	}
	shown := false
	for i, m := range s.Hours {
		if m < 0 || m > HoursMask {
			return badSchedule("the hours of day %d in the schedule of %s must fit in 24 bits", i+1, what)
		}
		shown = shown || m != 0
	}
	if !shown {
		return badSchedule("the schedule of %s has no hours at all, so it would never show", what)
	}
	return nil
}

// ValidateSchedules checks the board's schedule, each tile's, and each
// tile's showWhen (its test and what takes its place; who may read its
// number is the caller's to ask). A stand-in is checked once for both: it
// must be another tile on the board, and no tile may come back to itself
// through what takes the place of what.
func ValidateSchedules(board *Schedule, items []BoardItem) error {
	if board != nil {
		if err := board.validHours("the board"); err != nil {
			return err
		}
		if board.WhileOff != "" || board.ReplaceWith != "" {
			return badSchedule("the schedule of the board has only hours")
		}
	}
	byID := make(map[string]bool, len(items))
	for _, it := range items {
		byID[it.ID] = true
	}
	// standIns is, by tile, every tile that takes its place: by its schedule,
	// by its showWhen or by both.
	standIns := map[string][]string{}
	for _, it := range items {
		if s := it.Schedule; s != nil {
			if err := s.validHours(it.ID); err != nil {
				return err
			}
			if err := validWhileOff(it.ID, s.WhileOff, s.ReplaceWith, byID); err != nil {
				return err
			}
			if s.ReplaceWith != "" {
				standIns[it.ID] = append(standIns[it.ID], s.ReplaceWith)
			}
		}
		if w := it.ShowWhen; w != nil {
			if err := w.valid(it.ID); err != nil {
				return err
			}
			if err := validWhileOff(it.ID, w.WhileOff, w.ReplaceWith, byID); err != nil {
				return err
			}
			if w.ReplaceWith != "" {
				standIns[it.ID] = append(standIns[it.ID], w.ReplaceWith)
			}
		}
	}
	for _, it := range items {
		if err := noCircle(it.ID, standIns); err != nil {
			return err
		}
	}
	return nil
}

// validWhileOff checks what a tile does while it is off: close up, or give
// way to another tile on the board.
func validWhileOff(id, whileOff, replaceWith string, onBoard map[string]bool) error {
	switch whileOff {
	case WhileOffCloseUp:
		if replaceWith != "" {
			return badSchedule("%s names a tile to replace it with but closes up", id)
		}
	case WhileOffReplace:
		switch {
		case replaceWith == "":
			return badSchedule("%s replaces itself with another tile and does not say which", id)
		case replaceWith == id:
			return badSchedule("%s cannot be replaced by itself", id)
		case !onBoard[replaceWith]:
			return badSchedule("%s is replaced by %s, which is not on this board", id, replaceWith)
		}
	default:
		return badSchedule("whileOff of %s must be closeUp or replace", id)
	}
	return nil
}

// noCircle refuses a tile that comes back to itself by following what
// takes the place of what. Two tiles that replace each other are named
// as such.
func noCircle(from string, standIns map[string][]string) error {
	seen := map[string]bool{}
	next := standIns[from]
	for len(next) > 0 {
		at := next[0]
		next = next[1:]
		if at == from {
			for _, back := range standIns[from] {
				if slices.Contains(standIns[back], from) {
					return badSchedule("%s and %s cannot replace each other", from, back)
				}
			}
			return badSchedule("%s comes back to itself through the tiles that replace it", from)
		}
		if seen[at] {
			continue
		}
		seen[at] = true
		next = append(next, standIns[at]...)
	}
	return nil
}

func encodeSchedule(s *Schedule) ([]byte, error) {
	if s == nil {
		return nil, nil
	}
	return json.Marshal(s)
}

func decodeSchedule(raw []byte) (*Schedule, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	var s Schedule
	if err := json.Unmarshal(raw, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

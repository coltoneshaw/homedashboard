package store

import (
	"encoding/json"
	"errors"
	"fmt"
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

// ValidateSchedules checks the board's schedule and each tile's.
func ValidateSchedules(board *Schedule, items []BoardItem) error {
	if board != nil {
		if err := board.validHours("the board"); err != nil {
			return err
		}
		if board.WhileOff != "" || board.ReplaceWith != "" {
			return badSchedule("the schedule of the board has only hours")
		}
	}
	byID := make(map[string]BoardItem, len(items))
	for _, it := range items {
		byID[it.ID] = it
	}
	for _, it := range items {
		s := it.Schedule
		if s == nil {
			continue
		}
		if err := s.validHours(it.ID); err != nil {
			return err
		}
		switch s.WhileOff {
		case WhileOffCloseUp:
			if s.ReplaceWith != "" {
				return badSchedule("%s names a tile to replace it with but closes up", it.ID)
			}
		case WhileOffReplace:
			other, ok := byID[s.ReplaceWith]
			switch {
			case s.ReplaceWith == "":
				return badSchedule("%s replaces itself with another tile and does not say which", it.ID)
			case s.ReplaceWith == it.ID:
				return badSchedule("%s cannot be replaced by itself", it.ID)
			case !ok:
				return badSchedule("%s is replaced by %s, which is not on this board", it.ID, s.ReplaceWith)
			case other.Schedule != nil && other.Schedule.WhileOff == WhileOffReplace && other.Schedule.ReplaceWith == it.ID:
				return badSchedule("%s and %s cannot replace each other", it.ID, s.ReplaceWith)
			}
		default:
			return badSchedule("whileOff of %s must be closeUp or replace", it.ID)
		}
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
